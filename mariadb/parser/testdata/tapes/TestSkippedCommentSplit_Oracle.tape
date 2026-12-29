-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestSkippedCommentSplit_Oracle default#1
> query
| SELECT 1 /*!80000 /* /* */ */; SELECT 2 -- */
< result
< column "1" "INT" "int32"
< row
: int64 1
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!80000 /* /* */ */ + 3; SELECT 2 -- */
< result
< column "1  + 3" "INT" "int32"
< row
: int64 4
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!80000 /* /* /* */ */; SELECT 2 /* */
< result
< column "1" "INT" "int32"
< row
: int64 1
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!80000 /*!80000 /*! + 2 */ */; SELECT 2 /* */
< result
< column "1" "INT" "int32"
< row
: int64 1
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!80000 /* a */ ; /* b /* c */ ; */ + 3; SELECT 2 -- */
< result
< column "1  + 3" "INT" "int32"
< row
: int64 4
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*M!999999 /* /* */ ; */ + 3; SELECT 2 -- */
< result
< column "1  + 3" "INT" "int32"
< row
: int64 4
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*! + 1 /*!80000 /* /* */ ; */ + 2 */; SELECT 2 -- */ */
< result
< column "1  + 1  + 2" "INT" "int32"
< row
: int64 4
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!50701 /*! /* x */ + 10 # */
| ; SELECT 2 -- */
< result
< column "1" "INT" "int32"
< row
: int64 1
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*!80000 '/* ; */ ' ; */ + 3; SELECT 2 -- */
< result
< column "1  + 3" "INT" "int32"
< row
: int64 4
< result
< column "2" "INT" "int32"
< row
: int64 2
> query
| /*!80000 /* /* */ ; */ SELECT 1; SELECT 2 -- */
< result
< column "1" "INT" "int32"
< row
: int64 1
< result
< column "2" "INT" "int32"
< row
: int64 2
