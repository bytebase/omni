-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestCreateDatabaseOnEngine default#1
> exec
| CREATE DATABASE `cre"at\`ed\\`;
< ok 0 -
> query
| SELECT count() FROM system.databases WHERE name = ?
: string
| cre"at`ed\
< result
< column "count()" "UInt64" "uint64"
< row
: uint64 1
