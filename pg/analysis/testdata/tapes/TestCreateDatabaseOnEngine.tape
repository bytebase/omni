-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestCreateDatabaseOnEngine default#1
> exec
| CREATE ROLE created_owner
< ok 0 -
> query
| SELECT datcollate FROM pg_database WHERE datname = 'template1'
< result
< column "datcollate" "TEXT"
< row
: string
| en_US.utf8
> exec
| CREATE DATABASE "created" ENCODING "UTF8" LC_COLLATE "en_US.utf8";
< ok 0 -
> exec
| ALTER DATABASE "created" OWNER TO "created_owner";
< ok 0 -
> query
| SELECT pg_encoding_to_char(encoding), datcollate, pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'created'
< result
< column "pg_encoding_to_char" "NAME"
< column "datcollate" "TEXT"
< column "pg_get_userbyid" "NAME"
< row
: string
| UTF8
: string
| en_US.utf8
: string
| created_owner
