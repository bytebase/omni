-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestQueryErrorClearsPartialColumnsAndRows default#1
> exec
| CREATE PROCEDURE dbo.q_late_fail AS
| BEGIN
| 	SELECT 1 AS a;
| 	SELECT 1 / 0 AS b;
| END;
< ok 0 -
> query
| SELECT 1/0 AS v;
< error
| 8134 1 16 1 Divide by zero error encountered.
> query
| WITH d(n) AS (
| 	SELECT v FROM (VALUES (0),(1),(2),(3),(4),(5),(6),(7),(8),(9)) AS t(v)
| ),
| nums(x) AS (
| 	SELECT TOP (1200) ROW_NUMBER() OVER (ORDER BY (SELECT NULL))
| 	FROM d a CROSS JOIN d b CROSS JOIN d c CROSS JOIN d e
| )
| SELECT 1 / CASE WHEN x = 600 THEN 0 ELSE 1 END AS v
| FROM nums
| ORDER BY x;
< error
| 8134 1 16 1 Divide by zero error encountered.
> query
| EXEC dbo.q_late_fail;
< error
| 8134 1 16 4 proc=dbo.q_late_fail Divide by zero error encountered.
