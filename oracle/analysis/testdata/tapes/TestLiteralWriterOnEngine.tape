-- pin: default gvenzl/oracle-free:23.26.3-slim-faststart sha256:f5ff19033860d662c821cb04eb10483fa94f14f78eae252d054291ea07028093 23.26.3.0.0

== TestLiteralWriterOnEngine default#1
> query
| SELECT 'it''s "q"' AS "a b'c" FROM dual
< result
< column "a b'c" "CHAR" "string"
< row
: string
| it's "q"
> query
| SELECT 'back\slash \n \0 \x41 \Z' AS "a b'c" FROM dual
< result
< column "a b'c" "CHAR" "string"
< row
: string
| back\slash \n \0 \x41 \Z
> query
|q "SELECT 'line\nbreak\r\nend\r' AS \"a b'c\" FROM dual"
< result
< column "a b'c" "CHAR" "string"
< row
: string
|q "line\nbreak\r\nend\r"
> query
| SELECT 'a\
| b' AS "a b'c" FROM dual
< result
< column "a b'c" "CHAR" "string"
< row
: string
| a\
| b
> query
|q "SELECT 'a\\\r\nb' AS \"a b'c\" FROM dual"
< result
< column "a b'c" "CHAR" "string"
< row
: string
|q "a\\\r\nb"
> query
| SELECT 'trailing\' AS "a b'c" FROM dual
< result
< column "a b'c" "CHAR" "string"
< row
: string
| trailing\
> query
| SELECT 'é😀​' AS "a b'c" FROM dual
< result
< column "a b'c" "CHAR" "string"
< row
: string
| é😀​
> query
|q "SELECT 'a\x00b' AS \"a b'c\" FROM dual"
< result
< column "a b'c" "CHAR" "string"
< row
: string
|q "a\x00b"
> query
| SELECT TO_CLOB('é''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''x') || TO_CLOB('é''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''x') || TO_CLOB('é''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''xé''x') AS "a b'c" FROM dual
< result
< column "a b'c" "LongVarChar"
< row
: string
| é'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'xé'x
> query
| SELECT HEXTORAW('00275cff0a') AS "a b'c" FROM dual
< result
< column "a b'c" "RAW" "[]uint8"
< row
: bytes
|q "\x00'\\\xff\n"
