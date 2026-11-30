package driver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

// TestActivity reads the session's own query: the package's tapes hold one
// connection, so the query Activity runs is the one running under the name.
func TestActivity(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)

	none, err := d.Activity(ctx, "omni-activity-idle")
	if err != nil {
		t.Fatal(err)
	}
	if none.Session != nil {
		t.Fatalf("Session = %+v, want none", none.Session)
	}

	const name = "omni's activity"
	mustExec(t, d.db, "SET application_name = 'omni''s activity'")
	activity, err := d.Activity(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	s := activity.Session
	if s == nil {
		t.Fatal("Session = nil")
	}
	if s.PID == "" || s.ApplicationName != name || !strings.Contains(s.Query, "crdb_internal.cluster_queries") {
		t.Fatalf("Session = %+v", s)
	}
	if s.State == nil || *s.State != "executing" {
		t.Errorf("State = %v", s.State)
	}
	if s.Database == nil || *s.Database != testcontainer.Database(t) {
		t.Errorf("Database = %v", s.Database)
	}
	if s.User == nil || *s.User != "root" {
		t.Errorf("User = %v", s.User)
	}
	if s.ClientAddr == nil || *s.ClientAddr == "" {
		t.Errorf("ClientAddr = %v", s.ClientAddr)
	}
	if s.BackendStart == nil || s.QueryStart == nil || s.QueryStart.Before(*s.BackendStart) {
		t.Errorf("BackendStart = %v, QueryStart = %v", s.BackendStart, s.QueryStart)
	}
}

func TestActivitySession(t *testing.T) {
	sessionStart := time.Date(2026, 11, 20, 2, 0, 0, 0, time.UTC)
	queryStart := sessionStart.Add(5 * time.Minute)
	row := func(id, app string, clientAddr, start driver.Value) []driver.Value {
		return []driver.Value{
			{Kind: driver.String, String: id},
			{Kind: driver.String, String: "SELECT pg_sleep(20)"},
			{Kind: driver.String, String: "executing"},
			{Kind: driver.String, String: "smoke"},
			{Kind: driver.String, String: "root"},
			{Kind: driver.String, String: app},
			clientAddr,
			start,
			{Kind: driver.Timestamp, Time: queryStart},
		}
	}
	addr := driver.Value{Kind: driver.String, String: "[::1]:44768"}
	null := driver.Value{Kind: driver.Null}

	s := activitySession(&driver.Result{Rows: [][]driver.Value{
		row("01", "bytebase-taskrun-7", addr, driver.Value{Kind: driver.TimestampTZ, Time: sessionStart}),
		{{Kind: driver.String, String: "short row"}},
		row("02", "bytebase-taskrun-7", null, null),
		row("03", "other", addr, null),
	}}, "bytebase-taskrun-7")
	if s == nil || s.PID != "02" || s.ClientAddr != nil || s.BackendStart != nil || !s.QueryStart.Equal(queryStart) {
		t.Fatalf("Session = %+v, want the last matching row with its NULLs", s)
	}

	s = activitySession(&driver.Result{Rows: [][]driver.Value{
		row("01", "bytebase-taskrun-7", addr, driver.Value{Kind: driver.TimestampTZ, Time: sessionStart}),
	}}, "bytebase-taskrun-7")
	if s == nil || s.Query != "SELECT pg_sleep(20)" || *s.State != "executing" || *s.Database != "smoke" ||
		*s.User != "root" || *s.ClientAddr != "[::1]:44768" || !s.BackendStart.Equal(sessionStart) {
		t.Fatalf("Session = %+v", s)
	}

	nullID := activitySession(&driver.Result{Rows: [][]driver.Value{{null, null, null, null, null, null, null, null, null}}}, "")
	if nullID == nil || nullID.PID != "" || nullID.State != nil || nullID.QueryStart != nil {
		t.Fatalf("Session = %+v", nullID)
	}

	if s := activitySession(&driver.Result{}, "bytebase-taskrun-7"); s != nil {
		t.Fatalf("Session = %+v, want none", s)
	}
}
