-- pin: clickhouse21 yandex/clickhouse-server:21.3.2.5 sha256:2be193e482cccbff87c225e97ddbfa191b2b500bc7f72157a0ae3d85161ce9df 21.3.2.5

== TestClickHouse21CreateDatabase clickhouse21#1
> begin
< ok
> exec
| CREATE DATABASE `omni_ch21_plain`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni_ch21_plain'
< result
< column "name" "String" "string"
< row
: string
| omni_ch21_plain
> exec
| DROP DATABASE `omni_ch21_plain`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni ch21 space`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni ch21 space'
< result
< column "name" "String" "string"
< row
: string
| omni ch21 space
> exec
| DROP DATABASE `omni ch21 space`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni\`ch21\`tick`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni`ch21`tick'
< result
< column "name" "String" "string"
< row
: string
| omni`ch21`tick
> exec
| DROP DATABASE `omni\`ch21\`tick`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni\\ch21\\backslash`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni\\ch21\\backslash'
< result
< column "name" "String" "string"
< row
: string
| omni\ch21\backslash
> exec
| DROP DATABASE `omni\\ch21\\backslash`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni'ch21"quote`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni\'ch21"quote'
< result
< column "name" "String" "string"
< row
: string
| omni'ch21"quote
> exec
| DROP DATABASE `omni'ch21"quote`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni-ch21.dot`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni-ch21.dot'
< result
< column "name" "String" "string"
< row
: string
| omni-ch21.dot
> exec
| DROP DATABASE `omni-ch21.dot`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `omni_ch21_ünïcode`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'omni_ch21_ünïcode'
< result
< column "name" "String" "string"
< row
: string
| omni_ch21_ünïcode
> exec
| DROP DATABASE `omni_ch21_ünïcode`
< ok 0 -
> begin
< ok
> exec
| CREATE DATABASE `select`;
< ok 0 -
> commit
< ok
> query
| SELECT name FROM system.databases WHERE name = 'select'
< result
< column "name" "String" "string"
< row
: string
| select
> exec
| DROP DATABASE `select`
< ok 0 -
