-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestDefaultPrivilegesLargeObjectsMatchPG parser#1
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT UPDATE ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT, UPDATE ON LARGE OBJECTS TO a WITH GRANT OPTION
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT ALL ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT ALL PRIVILEGES ON LARGE OBJECTS TO PUBLIC
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO CURRENT_USER, a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT INSERT ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT USAGE ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT (a) ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE SELECT ON LARGE OBJECTS FROM a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR SELECT ON LARGE OBJECTS FROM a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE ALL ON LARGE OBJECTS FROM a CASCADE
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE UPDATE ON LARGE OBJECTS FROM a RESTRICT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES FOR ROLE a GRANT SELECT ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES FOR USER a IN SCHEMA s GRANT SELECT ON LARGE OBJECTS TO a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES IN SCHEMA s REVOKE ALL ON LARGE OBJECTS FROM PUBLIC
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| alter default privileges grant select on large objects to a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECT TO a
< error
| 42601 syntax error at or near "OBJECT"
| position: 60
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON OBJECTS TO a
< error
| 42601 syntax error at or near "OBJECTS"
| position: 54
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE TO a
< error
| 42601 syntax error at or near "TO"
| position: 60
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE
< error
| 42601 syntax error at end of input
| position: 59
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE "objects" TO a
< error
| 42601 syntax error at or near ""objects""
| position: 60
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS a TO a
< error
| 42601 syntax error at or near "a"
| position: 68
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO a GRANTED BY b
< error
| 42601 syntax error at or near "GRANTED"
| position: 73
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE SELECT ON LARGE OBJECTS FROM a GRANTED BY b
< error
| 42601 syntax error at or near "GRANTED"
| position: 76
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO a GRANTED BY b
< error
| 42601 syntax error at or near "GRANTED"
| position: 66
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO a WITH GRANT OPTION GRANTED BY b
< error
| 42601 syntax error at or near "GRANTED"
| position: 84
> exec
| SELECT 1/0;
| ALTER DEFAULT PRIVILEGES REVOKE SELECT ON TABLES FROM a GRANTED BY b CASCADE
< error
| 42601 syntax error at or near "GRANTED"
| position: 69
> exec
| SELECT 1/0;
| GRANT SELECT ON LARGE OBJECTS TO a
< error
| 42601 syntax error at or near "OBJECTS"
| position: 35
> exec
| SELECT 1/0;
| GRANT SELECT ON ALL LARGE OBJECTS TO a
< error
| 42601 syntax error at or near "LARGE"
| position: 33
> exec
| SELECT 1/0;
| CREATE TABLE objects (objects int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT 1 objects
< error
| 22012 division by zero
