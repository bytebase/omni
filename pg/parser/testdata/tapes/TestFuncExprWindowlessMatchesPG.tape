-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestFuncExprWindowlessMatchesPG default#1
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (true)
< error
| 42601 syntax error at or near "true"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t ((true))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (null)
< error
| 42601 syntax error at or near "null"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (1)
< error
| 42601 syntax error at or near "1"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t ('a')
< error
| 42601 syntax error at or near "'a'"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t ($1)
< error
| 42601 syntax error at or near "$1"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (DEFAULT)
< error
| 42601 syntax error at or near "DEFAULT"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a, true DESC)
< error
| 42601 syntax error at or near "true"
| position: 37
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a) INCLUDE (true)
< error
| 42601 syntax error at or near "true"
| position: 46
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (ROW(a, b))
< error
| 42601 syntax error at or near "("
| position: 37
> exec
| SELECT 1/0;
| CREATE INDEX i ON t ((ROW(a, b)))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (row)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (ARRAY[a])
< error
| 42601 syntax error at or near "ARRAY"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (CASE WHEN a THEN 1 END)
< error
| 42601 syntax error at or near "CASE"
| position: 34
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (EXISTS (SELECT 1))
< error
| 42601 syntax error at or near "("
| position: 41
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (grouping(a))
< error
| 42601 syntax error at or near "("
| position: 42
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (coalesce(a, b))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (merge_action())
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (json_arrayagg(a))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (current_schema())
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (collation for (a))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (public.lower(a))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a.b.c(x) DESC)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (row.f(a))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (s.f(a) COLLATE "C" text_ops (x = 1))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a.b)
< error
| 42601 syntax error at or near ")"
| position: 37
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a[1])
< error
| 42601 syntax error at or near ")"
| position: 38
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a.b[1](x))
< error
| 42601 syntax error at or near "("
| position: 40
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (a.*)
< error
| 42601 syntax error at or near ")"
| position: 37
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (left.f(a))
< error
| 42601 syntax error at or near "."
| position: 38
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (s.f '1')
< error
| 42601 syntax error at or near "'1'"
| position: 38
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (f(1) '1')
< error
| 42601 syntax error at or near "'1'"
| position: 39
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (f(a) OVER ())
< error
| 42601 syntax error at or near ")"
| position: 45
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (f(a) OVER w)
< error
| 42601 syntax error at or near "w"
| position: 44
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (f(a) FILTER (WHERE a))
< error
| 42601 syntax error at or near "a"
| position: 53
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (percentile_cont(0.5) WITHIN GROUP (ORDER BY a))
< error
| 42601 syntax error at or near "GROUP"
| position: 62
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (json_objectagg(a: b) OVER ())
< error
| 42601 syntax error at or near ")"
| position: 61
> exec
| SELECT 1/0;
| CREATE INDEX i ON t (f(a) over)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| INSERT INTO t VALUES (1) ON CONFLICT (true) DO NOTHING
< error
| 42601 syntax error at or near "true"
| position: 51
> exec
| SELECT 1/0;
| INSERT INTO t VALUES (1) ON CONFLICT (s.f(a)) DO NOTHING
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, EXCLUDE (ROW(a, b) WITH =))
< error
| 42601 syntax error at or near "("
| position: 48
> exec
| SELECT 1/0;
| ALTER TABLE t ADD EXCLUDE USING gist (s.f(a) WITH &&)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY RANGE (1)
< error
| 42601 syntax error at or near "1"
| position: 56
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY RANGE (CASE WHEN a THEN 1 END)
< error
| 42601 syntax error at or near "CASE"
| position: 56
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY RANGE (f(a) OVER ())
< error
| 42601 syntax error at or near "("
| position: 66
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY HASH (s.f(a) s.opc)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY RANGE (f(a) over)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE STATISTICS s ON true, a FROM t
< error
| 42601 syntax error at or near "true"
| position: 36
> exec
| SELECT 1/0;
| CREATE STATISTICS s ON ROW(a, b), a FROM t
< error
| 42601 syntax error at or near "("
| position: 39
> exec
| SELECT 1/0;
| CREATE STATISTICS s ON f(a) FILTER (WHERE a), a FROM t
< error
| 42601 syntax error at or near "FILTER"
| position: 41
> exec
| SELECT 1/0;
| CREATE STATISTICS s ON a, s.f(a) FROM t
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM f(a) OVER ()
< error
| 42601 syntax error at or near ")"
| position: 38
> exec
| SELECT 1/0;
| SELECT * FROM f(a) FILTER (WHERE a)
< error
| 42601 syntax error at or near "WHERE"
| position: 40
> exec
| SELECT 1/0;
| SELECT * FROM f(a) WITHIN GROUP (ORDER BY a)
< error
| 42601 syntax error at or near "("
| position: 45
> exec
| SELECT 1/0;
| SELECT * FROM f(a) filter (x)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM s.f(a) over
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM json_arrayagg(a) FILTER (WHERE a)
< error
| 42601 syntax error at or near "WHERE"
| position: 52
> exec
| SELECT 1/0;
| SELECT * FROM grouping(a)
< error
| 42601 syntax error at or near "("
| position: 35
> exec
| SELECT 1/0;
| SELECT * FROM current_schema()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM current_schema() OVER ()
< error
| 42601 syntax error at or near ")"
| position: 50
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL collation('a') '1'
< error
| 42601 syntax error at or near "'1'"
| position: 53
> exec
| SELECT 1/0;
| SELECT * FROM merge_action()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL true
< error
| 42601 syntax error at or near "true"
| position: 38
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL ROW(1)
< error
| 42601 syntax error at or near "("
| position: 41
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL text 'a'
< error
| 42601 syntax error at or near "'a'"
| position: 43
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL a.b
< error
| 42601 syntax error at end of input
| position: 41
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL coalesce
< error
| 42601 syntax error at end of input
| position: 46
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL a.b.c(x)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM t, LATERAL f(a) filter (x)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT * FROM ROWS FROM (1)
< error
| 42601 syntax error at or near "1"
| position: 38
> exec
| SELECT 1/0;
| SELECT * FROM ROWS FROM (a)
< error
| 42601 syntax error at or near ")"
| position: 39
> exec
| SELECT 1/0;
| SELECT * FROM ROWS FROM (f(a) OVER ())
< error
| 42601 syntax error at or near "OVER"
| position: 43
> exec
| SELECT 1/0;
| SELECT * FROM ROWS FROM (s.f(a), coalesce(1, 2))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CALL f() OVER ()
< error
| 42601 syntax error at or near "OVER"
| position: 22
> exec
| SELECT 1/0;
| CALL f(1) '1'
< error
| 42601 syntax error at or near "'1'"
| position: 23
> exec
| SELECT 1/0;
| SELECT current_schema()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT f(a) OVER (), count(*) FILTER (WHERE a), json_arrayagg(a) OVER () FROM t
< error
| 22012 division by zero
