-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestOpclassRecheckRemovedMatchesPG parser#1
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 79
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < (int4, int4) RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 92
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < recheck, FUNCTION 1 btint4cmp(int4, int4)
< error
| 42601 syntax error at or near "recheck"
| position: 79
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR SEARCH RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 90
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR ORDER BY integer_ops RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 104
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < "recheck"
< error
| 42601 syntax error at or near ""recheck""
| position: 79
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS FUNCTION 1 btint4cmp(int4, int4) RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 99
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS STORAGE int4 RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 79
> exec
| SELECT 1/0;
| ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 75
> exec
| SELECT 1/0;
| ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) FOR SEARCH RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 86
> exec
| SELECT 1/0;
| ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 < RECHECK
< error
| 42601 syntax error at or near "RECHECK"
| position: 66
> exec
| SELECT 1/0;
| CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int4, int4)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE recheck (recheck int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT 1 recheck
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT recheck FROM (SELECT 1 AS recheck) recheck
< error
| 22012 division by zero
