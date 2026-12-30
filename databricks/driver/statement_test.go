package driver

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go"
	sdkconfig "github.com/databricks/databricks-sdk-go/config"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

// sessionWorkspace runs every statement, and keeps the ones it was sent with the
// session of each.
type sessionWorkspace struct {
	t *testing.T
	// refuse is whether it opens no session, and fail a statement that fails.
	refuse bool
	fail   string
	// running is how many times a statement is still running when asked about.
	running int
	events  []string
}

func (w *sessionWorkspace) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	state := dbsql.StatementStateSucceeded
	switch {
	case r.Method == http.MethodPost && r.URL.Path == sessionsPath:
		w.events = append(w.events, "open")
		if w.refuse {
			return jsonResponse(r, http.StatusForbidden, map[string]string{"error_code": "PERMISSION_DENIED", "message": "no"})
		}
		return jsonResponse(r, http.StatusOK, map[string]string{"session_id": "x/1"})
	case r.Method == http.MethodDelete:
		require.Equal(w.t, sessionsPath+"/x%2F1?warehouse_id=w", r.URL.RequestURI())
		w.events = append(w.events, "close")
		return jsonResponse(r, http.StatusOK, struct{}{})
	case r.Method == http.MethodPost && r.URL.Path == statementsPath:
		var request statementRequest
		require.NoError(w.t, json.NewDecoder(r.Body).Decode(&request))
		if request.SessionID != "" {
			require.Empty(w.t, request.Catalog)
		} else {
			require.Equal(w.t, "c", request.Catalog)
		}
		w.events = append(w.events, request.SessionID+": "+request.Statement)
		if request.Statement == w.fail {
			state = dbsql.StatementStateFailed
		}
	default:
		w.events = append(w.events, r.Method+" "+r.URL.Path)
	}
	if w.running > 0 {
		w.running--
		state = dbsql.StatementStateRunning
	}
	return jsonResponse(r, http.StatusOK, statementResponse{StatementID: "s", Status: &dbsql.StatementStatus{State: state}, Manifest: &dbsql.ResultManifest{Schema: &dbsql.ResultSchema{}}})
}

func (w *sessionWorkspace) driver() *Driver {
	client, err := databricks.NewWorkspaceClient(&databricks.Config{Host: "https://workspace.invalid", Token: "t", HTTPTransport: w, HostMetadataResolver: func(context.Context, string) (*sdkconfig.HostMetadata, error) { return nil, nil }})
	require.NoError(w.t, err)
	return &Driver{client: client, warehouseID: "w", catalog: "c"}
}

func TestExecuteOpensASessionWhereItMatters(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		workspace    sessionWorkspace
		want         []string
		wantErr      string
	}{
		{
			name: "statements that need none", script: "CREATE TABLE t (a INT); DROP TABLE t",
			want: []string{": CREATE TABLE t (a INT)", ": DROP TABLE t"},
		},
		{name: "one statement", script: "USE SCHEMA s", want: []string{": USE SCHEMA s"}},
		{
			name: "a schema set for the next", script: "USE SCHEMA s; DROP TABLE t",
			want: []string{"open", "x/1: USE SCHEMA s", "x/1: DROP TABLE t", "close"},
		},
		{
			name: "a failure closes it", script: "USE SCHEMA s; DROP TABLE t; DROP TABLE u",
			workspace: sessionWorkspace{fail: "DROP TABLE t"},
			want:      []string{"open", "x/1: USE SCHEMA s", "x/1: DROP TABLE t", "close"},
			wantErr:   "FAILED",
		},
		{
			name: "a workspace that opens none runs nothing", script: "USE SCHEMA s; DROP TABLE t",
			workspace: sessionWorkspace{refuse: true}, want: []string{"open"}, wantErr: "failed to open a session",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &tc.workspace
			w.t = t
			_, err := w.driver().Execute(context.Background(), tc.script, driver.ExecuteOptions{})
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
			require.Equal(t, tc.want, w.events)
		})
	}
}

func TestRunningStatementIsWaitedFor(t *testing.T) {
	w := &sessionWorkspace{t: t, running: 1}
	_, err := w.driver().queryStatement(context.Background(), "DELETE FROM t")
	require.NoError(t, err)
	require.Equal(t, []string{": DELETE FROM t", "GET " + statementsPath + "/s"}, w.events)
}

// TestCanceledStatementStopsOnTheServer holds that a caller that leaves takes its
// statement with it.
func TestCanceledStatementStopsOnTheServer(t *testing.T) {
	w := &sessionWorkspace{t: t, running: 1 << 30}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := w.driver().queryStatement(ctx, "DELETE FROM t")
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, []string{": DELETE FROM t", "POST " + statementsPath + "/s/cancel"}, w.events)
}
