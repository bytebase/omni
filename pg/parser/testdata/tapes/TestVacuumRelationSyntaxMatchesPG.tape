-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestVacuumRelationSyntaxMatchesPG parser#1
> exec
| SELECT 1/0;
| ANALYZE ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY(a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE a *
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY a (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY (a) (a, b)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE a * (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE a *(a, b)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE VERBOSE ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE (VERBOSE) ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYSE ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY a, ONLY b, c *
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY s.a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY (s.a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY (a) (b), c * (d)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| analyze only a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM ONLY(a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM a *
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM FULL ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM FULL FREEZE VERBOSE ANALYZE ONLY a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM (ANALYZE) ONLY a (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM ANALYZE a * (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM (FULL, ANALYZE) a *, ONLY b
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| VACUUM ONLY a.b.c
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ANALYZE ONLY ONLY a
< error
| 42601 syntax error at or near "ONLY"
| position: 26
> exec
| SELECT 1/0;
| ANALYZE ONLY (a) *
< error
| 42601 syntax error at or near "*"
| position: 30
> exec
| SELECT 1/0;
| ANALYZE ONLY a *
< error
| 42601 syntax error at or near "*"
| position: 28
> exec
| SELECT 1/0;
| ANALYZE ONLY
< error
| 42601 syntax error at end of input
| position: 25
> exec
| SELECT 1/0;
| ANALYZE ONLY ()
< error
| 42601 syntax error at or near ")"
| position: 27
> exec
| SELECT 1/0;
| ANALYZE a * *
< error
| 42601 syntax error at or near "*"
| position: 25
> exec
| SELECT 1/0;
| ANALYZE * a
< error
| 42601 syntax error at or near "*"
| position: 21
> exec
| SELECT 1/0;
| ANALYZE ONLY (a, b)
< error
| 42601 syntax error at or near ","
| position: 28
> exec
| SELECT 1/0;
| ANALYZE ONLY ((a))
< error
| 42601 syntax error at or near "("
| position: 27
> exec
| SELECT 1/0;
| ANALYZE ONLY a (b) *
< error
| 42601 syntax error at or near "*"
| position: 32
> exec
| SELECT 1/0;
| ANALYZE a.*
< error
| 42601 syntax error at end of input
| position: 24
> exec
| SELECT 1/0;
| ANALYZE ONLY a x
< error
| 42601 syntax error at or near "x"
| position: 28
> exec
| SELECT 1/0;
| VACUUM ONLY a AS x
< error
| 42601 syntax error at or near "AS"
| position: 27
> exec
| SELECT 1/0;
| VACUUM FULL ONLY
< error
| 42601 syntax error at end of input
| position: 29
