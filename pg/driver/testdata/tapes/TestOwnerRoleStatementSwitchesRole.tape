-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestOwnerRoleStatementSwitchesRole default#1
> exec
| CREATE ROLE "o'w""ner" NOLOGIN;
< ok 0 -
> exec
| ALTER DATABASE "omni_testownerrolestatementswitchesrole" OWNER TO "o'w""ner";
< ok 0 -
> query
|
| 		SELECT
| 			u.rolname
| 		FROM
| 			pg_roles AS u JOIN pg_database AS d ON (d.datdba = u.oid)
| 		WHERE
| 			d.datname = current_database();
< result
< column "rolname" "NAME"
< row
: string
| o'w"ner
> exec
| BEGIN;
< ok 0 -
> exec
| SET SESSION ROLE "o'w""ner";
< ok 0 -
> query
| SELECT CURRENT_USER
< result
< column "current_user" "NAME"
< row
: string
| o'w"ner
> exec
| ROLLBACK;
< ok 0 -
> query
| SELECT CURRENT_USER
< result
< column "current_user" "NAME"
< row
: string
| postgres
