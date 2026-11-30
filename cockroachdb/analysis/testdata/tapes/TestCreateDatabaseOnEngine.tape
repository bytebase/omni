-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestCreateDatabaseOnEngine default#1
> exec
| CREATE ROLE created_owner
< ok 0 -
> exec
| CREATE DATABASE "cre""at`ed\" ENCODING "UTF8";
< ok 0 -
> exec
| ALTER DATABASE "cre""at`ed\" OWNER TO "created_owner";
< ok 0 -
> query
| SELECT owner FROM [SHOW DATABASES] WHERE database_name = $1
: string
| cre"at`ed\
< result
< column "owner" "NAME"
< row
: string
| created_owner
