package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

// streamRecorder records what a stream was told, and fails the callback it is
// asked to.
type streamRecorder struct {
	headers    []driver.ResultHeader
	batchSizes []int
	rows       [][]driver.Value
	ends       []driver.ResultEnd
	startErr   error
	rowsErr    error
	endErr     error
}

func (r *streamRecorder) OnResultStart(header driver.ResultHeader) error {
	r.headers = append(r.headers, header)
	return r.startErr
}

func (r *streamRecorder) OnRows(rows [][]driver.Value) error {
	r.batchSizes = append(r.batchSizes, len(rows))
	for _, row := range rows {
		r.rows = append(r.rows, slices.Clone(row))
	}
	return r.rowsErr
}

func (r *streamRecorder) OnResultEnd(end driver.ResultEnd) error {
	r.ends = append(r.ends, end)
	return r.endErr
}

// streamQuerySQL answers 1,200 rows, which take three batches.
const streamQuerySQL = "SELECT id + 1 AS id, concat('val-', id + 1) AS label FROM range(0, 1200) ORDER BY id"

// TestQueryStreamOverBatchSize streams a result of several batches from the
// warehouse, and holds Session.Query to the same rows.
func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	session, err := openTape(t).Session(ctx)
	require.NoError(t, err)

	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(ctx, session, streamQuerySQL, driver.QueryOptions{}, stream))
	require.Equal(t, []int{512, 512, 176}, stream.batchSizes)
	require.Len(t, stream.ends, 1)
	require.NoError(t, stream.ends[0].Err)
	require.False(t, stream.ends[0].Truncated)
	for i, row := range stream.rows {
		require.Equal(t, []driver.Value{
			{Kind: driver.Int64, Int64: int64(i + 1)},
			{Kind: driver.String, String: "val-" + strconv.Itoa(i+1)},
		}, row)
	}

	results, err := session.Query(ctx, streamQuerySQL, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, stream.headers[0].Columns, results[0].Columns)
	require.Equal(t, stream.rows, results[0].Rows)
}

// TestQueryStreamCallbackAbort holds that a callback's error ends the call after
// the batch it refused.
func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	session, err := openTape(t).Session(ctx)
	require.NoError(t, err)

	stop := errors.New("stop")
	stream := &streamRecorder{rowsErr: stop}
	require.ErrorIs(t, driver.QueryStream(ctx, session, streamQuerySQL, driver.QueryOptions{}, stream), stop)
	require.Equal(t, []int{512}, stream.batchSizes)
	require.Empty(t, stream.ends)
}

// fakeWorkspace answers the Statement Execution API over HTTP: response to
// every statement, and chunks[i] to the request for chunk i.
type fakeWorkspace struct {
	response statementResponse
	chunks   map[string]*resultData
	// fetched are the chunks asked for, in order.
	fetched []string
}

func (w *fakeWorkspace) RoundTrip(r *http.Request) (*http.Response, error) {
	var answer any = w.response
	status := http.StatusOK
	if _, index, ok := strings.Cut(r.URL.Path, "/result/chunks/"); ok {
		w.fetched = append(w.fetched, index)
		answer = w.chunks[index]
		if w.chunks[index] == nil {
			status = http.StatusNotFound
			answer = map[string]string{"error_code": "NOT_FOUND", "message": "the result expired"}
		}
	}
	return jsonResponse(r, status, answer)
}

func jsonResponse(r *http.Request, status int, answer any) (*http.Response, error) {
	body, err := json.Marshal(answer)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    r,
	}, nil
}

// newFakeWorkspace answers columns, and a chunk for each element of chunks.
func newFakeWorkspace(columns []dbsql.ColumnInfo, chunks ...[][]*string) *fakeWorkspace {
	w := &fakeWorkspace{chunks: map[string]*resultData{}}
	w.response = statementResponse{
		StatementID: "s1",
		Status:      &dbsql.StatementStatus{State: dbsql.StatementStateSucceeded},
		Manifest:    &dbsql.ResultManifest{Schema: &dbsql.ResultSchema{Columns: columns}},
	}
	for i, rows := range chunks {
		data := &resultData{DataArray: rows}
		if i+1 < len(chunks) {
			data.NextChunkIndex = i + 1
		}
		if i == 0 {
			w.response.Result = data
		}
		w.chunks[strconv.Itoa(i)] = data
	}
	return w
}

func openFakeSession(t *testing.T, w *fakeWorkspace) driver.Session {
	t.Helper()
	client, err := databricks.NewWorkspaceClient(&databricks.Config{
		Host: "https://workspace.invalid", Token: "t", HTTPTransport: w,
	})
	require.NoError(t, err)
	session, err := (&Driver{client: client, warehouseID: "w"}).Session(context.Background())
	require.NoError(t, err)
	return session
}

var idColumn = []dbsql.ColumnInfo{{Name: "id", TypeName: dbsql.ColumnInfoTypeNameInt}}

// cells is a row of texts, none of them NULL.
func cells(texts ...string) []*string {
	row := make([]*string, len(texts))
	for i := range texts {
		row[i] = &texts[i]
	}
	return row
}

// idRows is count rows counting up from first.
func idRows(first, count int) [][]*string {
	rows := make([][]*string, count)
	for i := range rows {
		rows[i] = cells(strconv.Itoa(first + i))
	}
	return rows
}

// TestQueryStreamReadsAChunkAtATime holds that batches cross chunks, and that a
// call that ends early asks for no chunk after the one it stopped in.
func TestQueryStreamReadsAChunkAtATime(t *testing.T) {
	stop := errors.New("stop")
	for _, tc := range []struct {
		name      string
		stream    streamRecorder
		opts      driver.QueryOptions
		fetched   []string
		batches   []int
		err       error
		truncated bool
	}{
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, err: stop},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, fetched: []string{"1"}, batches: []int{512}, err: stop},
		{name: "OnResultEnd fails", stream: streamRecorder{endErr: stop}, fetched: []string{"1", "2"}, batches: []int{512, 512, 176}, err: stop},
		{name: "the result ends", fetched: []string{"1", "2"}, batches: []int{512, 512, 176}},
		{name: "the byte cap ends it", opts: driver.QueryOptions{MaxResultBytes: 1}, batches: []int{1}, truncated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newFakeWorkspace(idColumn, idRows(1, 400), idRows(401, 400), idRows(801, 400))
			err := driver.QueryStream(context.Background(), openFakeSession(t, w), "SELECT id FROM t", tc.opts, &tc.stream)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.fetched, w.fetched)
			require.Equal(t, tc.batches, tc.stream.batchSizes)
			for i, row := range tc.stream.rows {
				require.Equal(t, []driver.Value{{Kind: driver.Int32, Int64: int64(i + 1)}}, row)
			}
			if tc.err == nil {
				require.Equal(t, tc.truncated, tc.stream.ends[0].Truncated)
			}
		})
	}
}

// TestQueryStreamFailureMidway holds that a chunk the workspace no longer has
// fails the statement whose rows it held, and ends the script.
func TestQueryStreamFailureMidway(t *testing.T) {
	w := newFakeWorkspace(idColumn, idRows(1, 600), idRows(601, 600))
	w.chunks["1"] = nil
	session := openFakeSession(t, w)
	const script = "SELECT id FROM t; SELECT 2"
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), session, script, driver.QueryOptions{}, stream))
	require.Len(t, stream.headers, 1)
	require.Equal(t, []int{512}, stream.batchSizes)
	require.Len(t, stream.ends, 1)
	require.ErrorContains(t, stream.ends[0].Err, "failed to fetch result chunk 1")

	results, err := session.Query(context.Background(), script, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.ErrorContains(t, results[0].Err, "failed to fetch result chunk 1")
	require.Empty(t, results[0].Columns)
	require.Empty(t, results[0].Rows)
}

// TestQueryReadsTheAnswer holds what Session.Query reads of one answer.
func TestQueryReadsTheAnswer(t *testing.T) {
	query := func(t *testing.T, w *fakeWorkspace, statement string, opts driver.QueryOptions) *driver.Result {
		t.Helper()
		results, err := openFakeSession(t, w).Query(context.Background(), statement, opts)
		require.NoError(t, err)
		require.Len(t, results, 1)
		return results[0]
	}

	t.Run("a query's columns and rows", func(t *testing.T) {
		result := query(t, newFakeWorkspace([]dbsql.ColumnInfo{
			{Name: "id", TypeName: dbsql.ColumnInfoTypeNameInt},
			{Name: "name", TypeName: dbsql.ColumnInfoTypeNameString},
		}, [][]*string{cells("1", "alpha"), {nil, nil}, cells("2", "")}), "SELECT id, name FROM t", driver.QueryOptions{})
		require.NoError(t, result.Err)
		require.Equal(t, []driver.Column{{Name: "id", TypeName: "INT"}, {Name: "name", TypeName: "STRING"}}, result.Columns)
		require.Equal(t, [][]driver.Value{
			{{Kind: driver.Int32, Int64: 1}, {Kind: driver.String, String: "alpha"}},
			{{Kind: driver.Null}, {Kind: driver.Null}},
			{{Kind: driver.Int32, Int64: 2}, {Kind: driver.String}},
		}, result.Rows)
	})

	t.Run("a query that returned no rows still states its columns", func(t *testing.T) {
		result := query(t, newFakeWorkspace(idColumn), "SELECT id FROM t", driver.QueryOptions{})
		require.NoError(t, result.Err)
		require.Len(t, result.Columns, 1)
		require.Empty(t, result.Rows)
	})

	t.Run("a query without columns is an error", func(t *testing.T) {
		result := query(t, newFakeWorkspace(nil), "SELECT 1", driver.QueryOptions{})
		require.EqualError(t, result.Err, "missing column info")
	})

	t.Run("a command states no columns, rows or count", func(t *testing.T) {
		result := query(t, newFakeWorkspace(nil), "CREATE TABLE t (a int)", driver.QueryOptions{})
		require.NoError(t, result.Err)
		require.Empty(t, result.Columns)
		require.Empty(t, result.Rows)
		require.Nil(t, result.AffectedRows)
	})

	t.Run("a row that does not match the columns is an error", func(t *testing.T) {
		result := query(t, newFakeWorkspace(idColumn, [][]*string{cells("1", "extra")}), "SELECT id FROM t", driver.QueryOptions{})
		require.EqualError(t, result.Err, "row has 2 cells but the statement states 1 columns")
	})

	t.Run("MaxResultBytes stops after the row that crosses it", func(t *testing.T) {
		result := query(t, newFakeWorkspace(idColumn, idRows(1, 2)), "SELECT id FROM t", driver.QueryOptions{MaxResultBytes: 1})
		require.NoError(t, result.Err)
		require.True(t, result.Truncated)
		require.Len(t, result.Rows, 1)
	})

	t.Run("the server's truncation is kept", func(t *testing.T) {
		w := newFakeWorkspace(idColumn, idRows(1, 1))
		w.response.Manifest.Truncated = true
		result := query(t, w, "SELECT id FROM t", driver.QueryOptions{})
		require.NoError(t, result.Err)
		require.True(t, result.Truncated)
	})
}
