package driver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bytebase/omni/driver"
)

// Activity reads the query running under applicationName from CockroachDB's
// own catalog. Its pg_stat_activity view answers no rows and it has no
// pg_blocking_pids, so PostgreSQL's query does not apply.
func (d *Driver) Activity(ctx context.Context, applicationName string) (*driver.Activity, error) {
	session, err := d.Session(ctx)
	if err != nil {
		return nil, err
	}
	defer session.Close()
	query := fmt.Sprintf(`
		SELECT
			q.session_id,
			q.query,
			q.phase,
			q.database,
			q.user_name,
			q.application_name,
			q.client_address,
			s.session_start,
			q.start
		FROM crdb_internal.cluster_queries AS q
		LEFT JOIN crdb_internal.cluster_sessions AS s
			ON s.session_id = q.session_id
		WHERE q.application_name = '%s'
		ORDER BY q.session_id
	`, strings.ReplaceAll(applicationName, "'", "''"))
	results, err := session.Query(ctx, query, driver.QueryOptions{})
	if err != nil {
		return nil, err
	}
	activity := &driver.Activity{}
	if len(results) > 0 {
		if results[0].Err != nil {
			return nil, results[0].Err
		}
		activity.Session = activitySession(results[0], applicationName)
	}
	return activity, nil
}

// activitySession is the last row of result running under applicationName.
func activitySession(result *driver.Result, applicationName string) *driver.BackendSession {
	var target *driver.BackendSession
	for _, row := range result.Rows {
		if len(row) < 9 {
			continue
		}
		s := driver.BackendSession{
			PID:             valueString(row[0]),
			Query:           valueString(row[1]),
			State:           optionalString(row[2]),
			Database:        optionalString(row[3]),
			User:            optionalString(row[4]),
			ApplicationName: valueString(row[5]),
			ClientAddr:      optionalString(row[6]),
			BackendStart:    optionalTime(row[7]),
			QueryStart:      optionalTime(row[8]),
		}
		if s.ApplicationName == applicationName {
			target = &s
		}
	}
	return target
}

func valueString(v driver.Value) string {
	if v.Kind == driver.Null {
		return ""
	}
	return v.String
}

func optionalString(v driver.Value) *string {
	if v.Kind == driver.Null {
		return nil
	}
	s := v.String
	return &s
}

func optionalTime(v driver.Value) *time.Time {
	if v.Kind != driver.Timestamp && v.Kind != driver.TimestampTZ {
		return nil
	}
	t := v.Time
	return &t
}
