package driver

import (
	"context"
	"slices"
	"strings"

	"github.com/bytebase/omni/driver"
)

// activityQuery reads the sessions of CockroachDB's own catalog: its
// pg_stat_activity view answers no rows and it has no pg_blocking_pids. A
// session waits on another when its transaction waits for a lock that the
// other's transaction holds; the target is the newest open session named $1.
const activityQuery = `
WITH waits AS (
	SELECT DISTINCT tw.session_id AS waiter, th.session_id AS holder
	FROM crdb_internal.cluster_locks AS w
	JOIN crdb_internal.cluster_locks AS h
		ON h.range_id = w.range_id AND h.lock_key = w.lock_key AND h.granted
	JOIN crdb_internal.cluster_transactions AS tw ON tw.id = w.txn_id
	JOIN crdb_internal.cluster_transactions AS th ON th.id = h.txn_id
	WHERE NOT w.granted AND tw.session_id != th.session_id
),
target AS (
	SELECT max(session_id) AS session_id
	FROM crdb_internal.cluster_sessions
	WHERE application_name = $1 AND status != 'CLOSED'
)
SELECT
	s.session_id,
	(SELECT string_agg(holder, ',' ORDER BY holder) FROM waits WHERE waiter = s.session_id),
	COALESCE(NULLIF(s.active_queries, ''), s.last_active_query),
	lower(s.status),
	(SELECT q.database FROM crdb_internal.cluster_queries AS q WHERE q.session_id = s.session_id LIMIT 1),
	s.user_name,
	s.application_name,
	s.client_address,
	s.session_start,
	t.start,
	s.active_query_start
FROM crdb_internal.cluster_sessions AS s
LEFT JOIN crdb_internal.cluster_transactions AS t ON t.id::STRING = s.kv_txn
WHERE s.status != 'CLOSED' AND (
	s.application_name = $1
	OR s.session_id IN (SELECT holder FROM waits WHERE waiter = (SELECT session_id FROM target))
	OR s.session_id IN (SELECT waiter FROM waits WHERE holder = (SELECT session_id FROM target))
)
ORDER BY s.session_id`

// Activity reads the newest open session named applicationName and the
// sessions whose locks it waits for or that wait for its locks. The login needs
// VIEWACTIVITY, which CockroachDB's lock and transaction views require.
func (d *Driver) Activity(ctx context.Context, applicationName string) (*driver.Activity, error) {
	rows, err := d.db.QueryContext(ctx, activityQuery, applicationName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []*driver.BackendSession
	for rows.Next() {
		var s driver.BackendSession
		var blockedBy *string
		if err := rows.Scan(
			&s.PID,
			&blockedBy,
			&s.Query,
			&s.State,
			&s.Database,
			&s.User,
			&s.ApplicationName,
			&s.ClientAddr,
			&s.BackendStart,
			&s.XactStart,
			&s.QueryStart,
		); err != nil {
			return nil, err
		}
		if blockedBy != nil {
			s.BlockedByPIDs = strings.Split(*blockedBy, ",")
		}
		sessions = append(sessions, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return activityOf(sessions, applicationName), nil
}

// activityOf splits sessions, ordered by ID, into the last one named
// applicationName and those blocking it or blocked by it.
func activityOf(sessions []*driver.BackendSession, applicationName string) *driver.Activity {
	activity := &driver.Activity{}
	for _, s := range sessions {
		if s.ApplicationName == applicationName {
			activity.Session = s
		}
	}
	target := activity.Session
	if target == nil {
		return activity
	}
	for _, s := range sessions {
		switch {
		case s == target:
		case slices.Contains(s.BlockedByPIDs, target.PID):
			activity.BlockedSessions = append(activity.BlockedSessions, s)
		case slices.Contains(target.BlockedByPIDs, s.PID):
			activity.BlockingSessions = append(activity.BlockingSessions, s)
		}
	}
	return activity
}
