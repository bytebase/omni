-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestActivity default#1
> query
|
| WITH waits AS (
| 	SELECT DISTINCT tw.session_id AS waiter, th.session_id AS holder
| 	FROM crdb_internal.cluster_locks AS w
| 	JOIN crdb_internal.cluster_locks AS h
| 		ON h.range_id = w.range_id AND h.lock_key = w.lock_key AND h.granted
| 	JOIN crdb_internal.cluster_transactions AS tw ON tw.id = w.txn_id
| 	JOIN crdb_internal.cluster_transactions AS th ON th.id = h.txn_id
| 	WHERE NOT w.granted AND tw.session_id != th.session_id
| ),
| target AS (
| 	SELECT max(session_id) AS session_id
| 	FROM crdb_internal.cluster_sessions
| 	WHERE application_name = $1 AND status != 'CLOSED'
| )
| SELECT
| 	s.session_id,
| 	(SELECT string_agg(holder, ',' ORDER BY holder) FROM waits WHERE waiter = s.session_id),
| 	COALESCE(NULLIF(s.active_queries, ''), s.last_active_query),
| 	lower(s.status),
| 	(SELECT q.database FROM crdb_internal.cluster_queries AS q WHERE q.session_id = s.session_id LIMIT 1),
| 	s.user_name,
| 	s.application_name,
| 	s.client_address,
| 	s.session_start,
| 	t.start,
| 	s.active_query_start
| FROM crdb_internal.cluster_sessions AS s
| LEFT JOIN crdb_internal.cluster_transactions AS t ON t.id::STRING = s.kv_txn
| WHERE s.status != 'CLOSED' AND (
| 	s.application_name = $1
| 	OR s.session_id IN (SELECT holder FROM waits WHERE waiter = (SELECT session_id FROM target))
| 	OR s.session_id IN (SELECT waiter FROM waits WHERE holder = (SELECT session_id FROM target))
| )
| ORDER BY s.session_id
: string
| omni-activity-idle
< result
< column "session_id" "TEXT"
< column "string_agg" "TEXT"
< column "coalesce" "TEXT"
< column "lower" "TEXT"
< column "database" "TEXT"
< column "user_name" "TEXT"
< column "application_name" "TEXT"
< column "client_address" "TEXT"
< column "session_start" "TIMESTAMPTZ"
< column "start" "TIMESTAMP"
< column "active_query_start" "TIMESTAMPTZ"
> exec
| CREATE TABLE t (id INT PRIMARY KEY, v INT); INSERT INTO t VALUES (1, 0), (2, 0)
< ok 2 -
> query
|
| WITH waits AS (
| 	SELECT DISTINCT tw.session_id AS waiter, th.session_id AS holder
| 	FROM crdb_internal.cluster_locks AS w
| 	JOIN crdb_internal.cluster_locks AS h
| 		ON h.range_id = w.range_id AND h.lock_key = w.lock_key AND h.granted
| 	JOIN crdb_internal.cluster_transactions AS tw ON tw.id = w.txn_id
| 	JOIN crdb_internal.cluster_transactions AS th ON th.id = h.txn_id
| 	WHERE NOT w.granted AND tw.session_id != th.session_id
| ),
| target AS (
| 	SELECT max(session_id) AS session_id
| 	FROM crdb_internal.cluster_sessions
| 	WHERE application_name = $1 AND status != 'CLOSED'
| )
| SELECT
| 	s.session_id,
| 	(SELECT string_agg(holder, ',' ORDER BY holder) FROM waits WHERE waiter = s.session_id),
| 	COALESCE(NULLIF(s.active_queries, ''), s.last_active_query),
| 	lower(s.status),
| 	(SELECT q.database FROM crdb_internal.cluster_queries AS q WHERE q.session_id = s.session_id LIMIT 1),
| 	s.user_name,
| 	s.application_name,
| 	s.client_address,
| 	s.session_start,
| 	t.start,
| 	s.active_query_start
| FROM crdb_internal.cluster_sessions AS s
| LEFT JOIN crdb_internal.cluster_transactions AS t ON t.id::STRING = s.kv_txn
| WHERE s.status != 'CLOSED' AND (
| 	s.application_name = $1
| 	OR s.session_id IN (SELECT holder FROM waits WHERE waiter = (SELECT session_id FROM target))
| 	OR s.session_id IN (SELECT waiter FROM waits WHERE holder = (SELECT session_id FROM target))
| )
| ORDER BY s.session_id
: string
| omni-target
< result
< column "session_id" "TEXT"
< column "string_agg" "TEXT"
< column "coalesce" "TEXT"
< column "lower" "TEXT"
< column "database" "TEXT"
< column "user_name" "TEXT"
< column "application_name" "TEXT"
< column "client_address" "TEXT"
< column "session_start" "TIMESTAMPTZ"
< column "start" "TIMESTAMP"
< column "active_query_start" "TIMESTAMPTZ"
< row
: string
| 18f01d34d92861320000000000000001
: null
: string
| UPDATE t SET v = 1 WHERE id = 1
: string
| idle
: null
: string
| root
: string
| omni-holder
: string
| 172.17.0.1:55328
: time 2026-12-11T05:52:44.139765Z
: time 2026-12-11T05:52:44.142309Z
: null
< row
: string
| 18f01d34d938db5b0000000000000001
: string
| 18f01d34d92861320000000000000001
: string
| UPDATE t SET v = 2 WHERE id = 1
: string
| active
: string
| omni_testactivity
: string
| root
: string
| omni-target
: string
| 172.17.0.1:55330
: time 2026-12-11T05:52:44.140827Z
: time 2026-12-11T05:52:44.144007Z
: time 2026-12-11T05:52:44.145705Z
< row
: string
| 18f01d34d9456b7d0000000000000001
: string
| 18f01d34d938db5b0000000000000001
: string
| UPDATE t SET v = 3 WHERE id = 2
: string
| active
: string
| omni_testactivity
: string
| root
: string
| omni-reader
: string
| 172.17.0.1:55342
: time 2026-12-11T05:52:44.141658Z
: time 2026-12-11T05:52:44.146106Z
: time 2026-12-11T05:52:44.146033Z

== TestActivity default#2
> exec
| SET application_name = 'omni-holder'
< ok 0 -
> begin
< ok
> exec
| UPDATE t SET v = 1 WHERE id = 1
< ok 1 -
> rollback
< ok

== TestActivity default#3
> exec
| SET application_name = 'omni-target'
< ok 0 -
> begin
< ok
> exec
| UPDATE t SET v = 1 WHERE id = 2
< ok 1 -
> exec
| UPDATE t SET v = 2 WHERE id = 1
< ok 1 -
> rollback
< ok

== TestActivity default#4
> exec
| SET application_name = 'omni-reader'
< ok 0 -
> exec
| UPDATE t SET v = 3 WHERE id = 2
< ok 1 -
