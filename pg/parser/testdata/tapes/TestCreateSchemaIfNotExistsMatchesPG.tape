-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestCreateSchemaIfNotExistsMatchesPG parser#1
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS s CREATE TABLE n (id int)
< error
| 0A000 CREATE SCHEMA IF NOT EXISTS cannot include schema elements
| position: 43
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS AUTHORIZATION r CREATE TABLE n (id int)
< error
| 0A000 CREATE SCHEMA IF NOT EXISTS cannot include schema elements
| position: 57
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS s AUTHORIZATION r CREATE VIEW v AS SELECT 1 CREATE SEQUENCE q
< error
| 0A000 CREATE SCHEMA IF NOT EXISTS cannot include schema elements
| position: 59
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS s
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS s AUTHORIZATION r
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA IF NOT EXISTS AUTHORIZATION r
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA s CREATE TABLE n (id int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA AUTHORIZATION r CREATE TABLE n (id int)
< error
| 22012 division by zero
