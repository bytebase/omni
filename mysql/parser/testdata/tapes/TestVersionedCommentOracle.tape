-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestVersionedCommentOracle default#1
> query
| SELECT 1 /*!80046 + 1 */
< result
< column "1  + 1" "BIGINT" "int64"
< row
: int64 2
> query
| SELECT 1 /*!80047 + 1 */
< result
< column "1" "BIGINT" "int64"
< row
: int64 1
> query
| SELECT 1 /*!50000 + 1 */
< result
< column "1  + 1" "BIGINT" "int64"
< row
: int64 2
> query
| SELECT 1 /*!99999 + 1 */
< result
< column "1" "BIGINT" "int64"
< row
: int64 1
