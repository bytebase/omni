-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestRoutineBodyStatementsMatchPG parser#1
> exec
| SELECT 1/0;
| CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC RETURN 1; END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; RETURN 2; END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC ; END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC ; ; SELECT 1; END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC RETURN 1 END
< error
| 42601 syntax error at or near "END"
| position: 80
> exec
| SELECT 1/0;
| CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; RETURN 2 END
< error
| 42601 syntax error at or near "END"
| position: 90
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC; zzz END
< error
| 42601 syntax error at or near "zzz"
| position: 47
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC zzz END
< error
| 42601 syntax error at or near "zzz"
| position: 46
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC zzz; END
< error
| 42601 syntax error at or near "zzz"
| position: 46
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC a; END
< error
| 42601 syntax error at or near "a"
| position: 46
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC RETURN a zzz; END
< error
| 42601 syntax error at or near "zzz"
| position: 55
> exec
| SELECT 1/0;
| CREATE FUNCTION a() BEGIN ATOMIC RETURNING a; END
< error
| 42601 syntax error at or near "RETURNING"
| position: 46
