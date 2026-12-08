-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestReturningWithSyntaxMatchesPG parser#1
> exec
| SELECT 1/0;
| INSERT INTO t VALUES (1) RETURNING WITH (OLD AS o) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| INSERT INTO t DEFAULT VALUES RETURNING WITH (NEW AS n) n.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| INSERT INTO t VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 2 RETURNING WITH (OLD AS o, NEW AS n) o.a, n.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| UPDATE t SET a = 1 RETURNING WITH (NEW AS n) n.*
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| UPDATE t SET a = 1 FROM u WHERE t.a = u.a RETURNING WITH (OLD AS o) *
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| UPDATE t SET a = 1 RETURNING WITH (NEW AS n) n.a + 1 AS x
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t USING u RETURNING WITH (OLD AS o, NEW AS n) o, n
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t WHERE CURRENT OF c RETURNING WITH (OLD AS o) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.a, merge_action()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| WITH x AS (UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a) SELECT * FROM x
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| COPY (DELETE FROM t RETURNING WITH (OLD AS o) o.a) TO STDOUT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| EXPLAIN DELETE FROM t RETURNING WITH (OLD AS o) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| PREPARE p AS UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE RULE r AS ON UPDATE TO t DO INSTEAD UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o) o.a; END
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o, OLD AS p) o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS t) t.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS old, NEW AS new) old.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS new, NEW AS old) new.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS "O") "O".a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS a, NEW AS b, OLD AS c) 1
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING with(old as o)o.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS int) 1
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS between) 1
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS left) 1
< error
| 42601 syntax error at or near "left"
| position: 50
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS with) 1
< error
| 42601 syntax error at or near "with"
| position: 50
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o)
< error
| 42601 syntax error at end of input
| position: 52
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH () o.a
< error
| 42601 syntax error at or near ")"
| position: 43
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o,) 1
< error
| 42601 syntax error at or near ")"
| position: 52
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD o) 1
< error
| 42601 syntax error at or near "o"
| position: 47
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH OLD AS o 1
< error
| 42601 syntax error at or near "OLD"
| position: 42
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o) WITH (NEW AS n) 1
< error
| 42601 syntax error at or near "WITH"
| position: 53
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING old.a, WITH (OLD AS o) 1
< error
| 42601 syntax error at or near "WITH"
| position: 44
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS 'o') 1
< error
| 42601 syntax error at or near "'o'"
| position: 50
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o.p) 1
< error
| 42601 syntax error at or near "."
| position: 51
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD = o) 1
< error
| 42601 syntax error at or near "="
| position: 47
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (BOTH AS o) 1
< error
| 42601 syntax error at or near "BOTH"
| position: 43
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH (OLD AS o) o.a INTO x
< error
| 42601 syntax error at or near "INTO"
| position: 57
> exec
| SELECT 1/0;
| DELETE FROM t RETURNING WITH
< error
| 42601 syntax error at end of input
| position: 41
> exec
| SELECT 1/0;
| SELECT 1 RETURNING WITH (OLD AS o) 1
< error
| 42601 syntax error at or near "RETURNING"
| position: 22
