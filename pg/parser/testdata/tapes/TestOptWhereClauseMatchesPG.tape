-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestOptWhereClauseMatchesPG parser#1
> exec
| SELECT 1/0;
| ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE (a > 0)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE a > 0
< error
| 42601 syntax error at or near "a"
| position: 56
> exec
| SELECT 1/0;
| ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE (a) OR b
< error
| 42601 syntax error at or near "OR"
| position: 60
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, EXCLUDE USING gist (a WITH &&) WHERE (a IS NOT NULL) DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, EXCLUDE USING gist (a WITH &&) WHERE a IS NOT NULL)
< error
| 42601 syntax error at or near "a"
| position: 73
> exec
| SELECT 1/0;
| ALTER PUBLICATION p ADD TABLE t WHERE (a > 0)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER PUBLICATION p ADD TABLE t WHERE a > 0
< error
| 42601 syntax error at or near "a"
| position: 51
