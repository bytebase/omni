-- pin: driver aws:redshift:1.0.613398 sha256:f1824e4557437d8831eceb491cab0c5e11b6fcc467f56ebeec57a7e499bd035c 2027-01-02

== TestCountAffectedRows driver#1
> begin
< ok
> exec
|
| 		DROP TABLE IF EXISTS public.omni_stats_probe;
< ok 0 -
> exec
|
| 		CREATE TABLE public.omni_stats_probe (a int);
< ok 0 -
> exec
|
| 		INSERT INTO public.omni_stats_probe
| 			WITH RECURSIVE numbers(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM numbers WHERE n < 100)
| 			SELECT 1 FROM numbers;
< ok 100 -
> exec
|
| 		ANALYZE public.omni_stats_probe;
< ok 0 -
> commit
< ok
> query
| EXPLAIN DELETE FROM public.omni_stats_probe WHERE a = 1
< result
< column "QUERY PLAN" "VARCHAR" "string"
< row
: string
| XN Seq Scan on omni_stats_probe  (cost=0.00..1.25 rows=100 width=6)
< row
: string
|   Filter: (a = 1)
> exec
| DROP TABLE IF EXISTS public.omni_stats_probe
< ok 0 -
