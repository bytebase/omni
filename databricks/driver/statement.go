package driver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/databricks/databricks-sdk-go/client"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"
)

const (
	statementsPath = "/api/2.0/sql/statements"
	// sessionsPath is not in the API's reference. Databricks' own connectors open
	// their sessions there, such as SeaDatabricksClient of databricks-sql-python.
	sessionsPath = "/api/2.0/sql/sessions"

	// firstPoll and lastPoll bound the wait between two looks at a statement that
	// is still running.
	firstPoll = 500 * time.Millisecond
	lastPoll  = 5 * time.Second
	// cleanupTimeout bounds a request that ends something after its caller left.
	cleanupTimeout = 10 * time.Second
)

// The types below are the Statement Execution API's, which the SDK has too. Its
// own read a null cell as an empty string, so NULL and an empty
// STRING were one value, have
// no session, and stop waiting for a statement after 20 minutes.
//
// https://docs.databricks.com/api/workspace/statementexecution/executestatement
type statementRequest struct {
	Catalog     string            `json:"catalog,omitempty"`
	Disposition dbsql.Disposition `json:"disposition,omitempty"`
	Format      dbsql.Format      `json:"format,omitempty"`
	RowLimit    int64             `json:"row_limit,omitempty"`
	Schema      string            `json:"schema,omitempty"`
	SessionID   string            `json:"session_id,omitempty"`
	Statement   string            `json:"statement"`
	WarehouseID string            `json:"warehouse_id"`
}

type statementResponse struct {
	StatementID string                 `json:"statement_id"`
	Status      *dbsql.StatementStatus `json:"status"`
	Manifest    *dbsql.ResultManifest  `json:"manifest"`
	Result      *resultData            `json:"result"`
}

type resultData struct {
	// DataArray holds the rows, a null cell being nil.
	DataArray      [][]*string          `json:"data_array"`
	NextChunkIndex int                  `json:"next_chunk_index"`
	ExternalLinks  []dbsql.ExternalLink `json:"external_links"`
}

// call sends one request to the workspace.
func (d *Driver) call(ctx context.Context, method, path string, query map[string]any, request, response any) error {
	api, err := d.api()
	if err != nil {
		return err
	}
	headers := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	if id := api.Config.WorkspaceID; id != "" {
		headers["X-Databricks-Workspace-Id"] = id
	}
	return api.Do(ctx, method, path, headers, query, request, response)
}

// api returns the client that sends the requests of this file, built once: it
// holds the limit on their rate.
func (d *Driver) api() (*client.DatabricksClient, error) {
	d.apiOnce.Do(func() { d.apiClient, d.apiErr = client.New(d.client.Config) })
	return d.apiClient, d.apiErr
}

// runStatement runs one statement and waits for its end, however long it takes.
// A statement the caller stops waiting for is canceled.
func (d *Driver) runStatement(ctx context.Context, request statementRequest) (*statementResponse, error) {
	response := &statementResponse{}
	if err := d.call(ctx, http.MethodPost, statementsPath, nil, request, response); err != nil {
		return nil, err
	}
	path := statementsPath + "/" + url.PathEscape(response.StatementID)
	for wait := firstPoll; ; wait = min(wait*2, lastPoll) {
		if response.Status == nil {
			return nil, errors.New("the answer states no status")
		}
		switch response.Status.State {
		case dbsql.StatementStateSucceeded:
			return response, nil
		case dbsql.StatementStatePending, dbsql.StatementStateRunning:
		default:
			if failure := response.Status.Error; failure != nil {
				return nil, fmt.Errorf("%s: %s %s", response.Status.State, failure.ErrorCode, failure.Message)
			}
			return nil, fmt.Errorf("%s", response.Status.State)
		}
		err := sleep(ctx, wait)
		if err == nil {
			response = &statementResponse{}
			err = d.call(ctx, http.MethodGet, path, nil, nil, response)
		}
		if err != nil {
			if ctx.Err() != nil {
				d.cleanUp(ctx, http.MethodPost, path+"/cancel", nil)
			}
			return nil, err
		}
	}
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-timer.C:
		return nil
	}
}

// openSession opens a session in the driver's catalog, in which a statement sees
// what the ones before it set. closeSession ends it and rolls back a transaction
// it left open.
func (d *Driver) openSession(ctx context.Context) (id string, err error) {
	request := struct {
		WarehouseID string `json:"warehouse_id"`
		Catalog     string `json:"catalog,omitempty"`
	}{d.warehouseID, d.catalog}
	var response struct {
		SessionID string `json:"session_id"`
	}
	if err := d.call(ctx, http.MethodPost, sessionsPath, nil, request, &response); err != nil {
		return "", fmt.Errorf("failed to open a session: %w", err)
	}
	if response.SessionID == "" {
		return "", errors.New("failed to open a session: the answer names none")
	}
	return response.SessionID, nil
}

func (d *Driver) closeSession(ctx context.Context, id string) {
	d.cleanUp(ctx, http.MethodDelete, sessionsPath+"/"+url.PathEscape(id), map[string]any{"warehouse_id": d.warehouseID})
}

// cleanUp ends something on the server after its use, also when ctx is done. A
// failure changes no result: the service ends an idle session itself.
func (d *Driver) cleanUp(ctx context.Context, method, path string, query map[string]any) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	_ = d.call(ctx, method, path, query, nil, nil)
}
