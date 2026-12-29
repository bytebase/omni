-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestVersionedCommentOracle default#1
> query
| SELECT 1 /*M!110808 + 1 */
< result
< column "1  + 1" "INT" "int32"
< row
: int64 2
> query
| SELECT 1 /*M!110809 + 1 */
< result
< column "1" "INT" "int32"
< row
: int64 1
> query
| SELECT 1 /*!80000 + 1 */
< result
< column "1" "INT" "int32"
< row
: int64 1
> query
| SELECT 1 /*M!80000 + 1 */
< result
< column "1  + 1" "INT" "int32"
< row
: int64 2
