-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestCreateDatabaseOnEngine default#1
> exec
| CREATE DATABASE `cre"at``ed\` CHARACTER SET latin1 COLLATE latin1_bin;
< ok 1 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| cre"at`ed\
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| latin1
: bytes
| latin1_bin
