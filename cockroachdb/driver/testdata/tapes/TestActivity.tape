-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestActivity default#1
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| SELECT
| 			q.session_id,
| 			q.query,
| 			q.phase,
| 			q.database,
| 			q.user_name,
| 			q.application_name,
| 			q.client_address,
| 			s.session_start,
| 			q.start
| 		FROM crdb_internal.cluster_queries AS q
| 		LEFT JOIN crdb_internal.cluster_sessions AS s
| 			ON s.session_id = q.session_id
| 		WHERE q.application_name = 'omni-activity-idle'
| 		ORDER BY q.session_id;
< result
< column "session_id" "TEXT"
< column "query" "TEXT"
< column "phase" "TEXT"
< column "database" "TEXT"
< column "user_name" "TEXT"
< column "application_name" "TEXT"
< column "client_address" "TEXT"
< column "session_start" "TIMESTAMPTZ"
< column "start" "TIMESTAMPTZ"
> exec
| SET application_name = 'omni''s activity'
< ok 0 -
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| SELECT
| 			q.session_id,
| 			q.query,
| 			q.phase,
| 			q.database,
| 			q.user_name,
| 			q.application_name,
| 			q.client_address,
| 			s.session_start,
| 			q.start
| 		FROM crdb_internal.cluster_queries AS q
| 		LEFT JOIN crdb_internal.cluster_sessions AS s
| 			ON s.session_id = q.session_id
| 		WHERE q.application_name = 'omni''s activity'
| 		ORDER BY q.session_id;
< result
< column "session_id" "TEXT"
< column "query" "TEXT"
< column "phase" "TEXT"
< column "database" "TEXT"
< column "user_name" "TEXT"
< column "application_name" "TEXT"
< column "client_address" "TEXT"
< column "session_start" "TIMESTAMPTZ"
< column "start" "TIMESTAMPTZ"
< row
: string
| 18ecc6bf488956d10000000000000001
: string
| SELECT q.session_id, q.query, q.phase, q.database, q.user_name, q.application_name, q.client_address, s.session_start, q.start FROM crdb_internal.cluster_queries AS q LEFT JOIN crdb_internal.cluster_sessions AS s ON s.session_id = q.session_id WHERE q.application_name = e'omni\'s activity' ORDER BY q.session_id
: string
| executing
: string
| omni_testactivity
: string
| root
: string
| omni's activity
: string
| 172.17.0.1:37912
: time 2026-11-30T08:54:36.272228Z
: time 2026-11-30T08:54:36.288135Z
