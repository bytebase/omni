package driver

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

// TestActivity holds a lock chain on the server: holder has row 1, the target
// has row 2 and waits for row 1, and reader waits for row 2. Each connection is
// a tape stream of its own, so the statements that wait replay in any order.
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

	mustExec(t, d.db, "CREATE TABLE t (id INT PRIMARY KEY, v INT); INSERT INTO t VALUES (1, 0), (2, 0)")
	holder := sessionNamed(t, "omni-holder")
	target := sessionNamed(t, "omni-target")
	reader := sessionNamed(t, "omni-reader")
	holderTx := beginUpdate(t, holder, 1)
	targetTx := beginUpdate(t, target, 2)
	targetDone := execAsync(targetTx, "UPDATE t SET v = 2 WHERE id = 1")
	readerDone := execAsync(reader, "UPDATE t SET v = 3 WHERE id = 2")

	var activity *driver.Activity
	for deadline := time.Now().Add(30 * time.Second); ; {
		if activity, err = d.Activity(ctx, "omni-target"); err != nil {
			t.Fatal(err)
		}
		if len(activity.BlockingSessions) > 0 && len(activity.BlockedSessions) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no lock chain in %+v", activity)
		}
		time.Sleep(200 * time.Millisecond)
	}

	s := activity.Session
	if s.Query != "UPDATE t SET v = 2 WHERE id = 1" || s.State == nil || *s.State != "active" {
		t.Errorf("Session = %+v", s)
	}
	if s.Database == nil || *s.Database != testcontainer.Database(t) || s.User == nil || *s.User != "root" ||
		s.ClientAddr == nil || *s.ClientAddr == "" {
		t.Errorf("Session = %+v", s)
	}
	if s.BackendStart == nil || s.XactStart == nil || s.QueryStart == nil ||
		s.XactStart.Before(*s.BackendStart) || s.QueryStart.Before(*s.XactStart) {
		t.Errorf("BackendStart = %v, XactStart = %v, QueryStart = %v", s.BackendStart, s.XactStart, s.QueryStart)
	}
	if len(activity.BlockingSessions) != 1 || len(activity.BlockedSessions) != 1 {
		t.Fatalf("BlockingSessions = %+v, BlockedSessions = %+v", activity.BlockingSessions, activity.BlockedSessions)
	}
	blocking, blocked := activity.BlockingSessions[0], activity.BlockedSessions[0]
	if blocking.ApplicationName != "omni-holder" || !slices.Equal(s.BlockedByPIDs, []string{blocking.PID}) {
		t.Errorf("BlockingSessions = %+v, target blocked by %v", blocking, s.BlockedByPIDs)
	}
	// An idle session in a transaction reports the last statement it ran.
	if blocking.Query != "UPDATE t SET v = 1 WHERE id = 1" || *blocking.State != "idle" || blocking.XactStart == nil {
		t.Errorf("BlockingSessions = %+v", blocking)
	}
	if blocked.ApplicationName != "omni-reader" || !slices.Equal(blocked.BlockedByPIDs, []string{s.PID}) {
		t.Errorf("BlockedSessions = %+v", blocked)
	}

	if err := holderTx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := <-targetDone; err != nil {
		t.Fatal(err)
	}
	if err := targetTx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := <-readerDone; err != nil {
		t.Fatal(err)
	}
}

func sessionNamed(t *testing.T, name string) *sql.DB {
	t.Helper()
	db := testcontainer.Open(t)
	mustExec(t, db, "SET application_name = '"+name+"'")
	return db
}

func beginUpdate(t *testing.T, db *sql.DB, id int) *sql.Tx {
	t.Helper()
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(context.Background(), fmt.Sprintf("UPDATE t SET v = 1 WHERE id = %d", id)); err != nil {
		t.Fatal(err)
	}
	return tx
}

func execAsync(db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, statement string) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(context.Background(), statement)
		done <- err
	}()
	return done
}

func TestActivityOf(t *testing.T) {
	session := func(pid, app string, blockedBy ...string) *driver.BackendSession {
		return &driver.BackendSession{PID: pid, ApplicationName: app, BlockedByPIDs: blockedBy}
	}
	pids := func(sessions []*driver.BackendSession) []string {
		var out []string
		for _, s := range sessions {
			out = append(out, s.PID)
		}
		return out
	}

	a := activityOf([]*driver.BackendSession{
		session("01", "holder"),
		session("02", "bytebase-taskrun-7"),
		session("03", "bytebase-taskrun-7", "01", "04"),
		session("04", "other"),
		session("05", "reader", "03"),
		session("06", "reader", "02"),
	}, "bytebase-taskrun-7")
	if a.Session == nil || a.Session.PID != "03" {
		t.Fatalf("Session = %+v, want the last session named", a.Session)
	}
	if got := pids(a.BlockingSessions); !slices.Equal(got, []string{"01", "04"}) {
		t.Errorf("BlockingSessions = %v", got)
	}
	if got := pids(a.BlockedSessions); !slices.Equal(got, []string{"05"}) {
		t.Errorf("BlockedSessions = %v", got)
	}

	if a := activityOf([]*driver.BackendSession{session("01", "other")}, "bytebase-taskrun-7"); a.Session != nil {
		t.Fatalf("Session = %+v, want none", a.Session)
	}
}
