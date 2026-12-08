-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestMissingNamesMatchPG parser#1
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR CLASS b USING c
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR FAMILY b USING c
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR CLASS USING a
< error
| 42601 syntax error at or near "USING"
| position: 50
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR FAMILY USING a
< error
| 42601 syntax error at or near "USING"
| position: 51
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR CLASS b c
< error
| 42601 syntax error at or near "c"
| position: 52
> exec
| SELECT 1/0;
| ALTER EXTENSION a ADD OPERATOR FAMILY b USING
< error
| 42601 syntax error at end of input
| position: 58
> exec
| SELECT 1/0;
| CREATE FUNCTION a(b c.d%TYPE) RETURNS int LANGUAGE sql RETURN 1
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION a(a.% TYPE)
< error
| 42601 syntax error at or near "%"
| position: 33
> exec
| SELECT 1/0;
| ALTER SYSTEM SET a TO TRUE
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER SYSTEM SET TO TRUE
< error
| 42601 syntax error at or near "TO"
| position: 30
