package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"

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
const streamQuerySQL = "SELECT n AS id, 'val-' || n::varchar AS label FROM generate_series(1, 1200) AS n ORDER BY n"

// TestQueryStreamOverBatchSize streams a result of several batches from the
// cluster, and holds Session.Query to the same rows.
func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	session, err := openLive(t).Session(ctx)
	require.NoError(t, err)
	defer session.Close()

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
	session, err := openLive(t).Session(ctx)
	require.NoError(t, err)
	defer session.Close()

	stop := errors.New("stop")
	stream := &streamRecorder{rowsErr: stop}
	require.ErrorIs(t, driver.QueryStream(ctx, session, streamQuerySQL, driver.QueryOptions{}, stream), stop)
	require.Equal(t, []int{512}, stream.batchSizes)
	require.Empty(t, stream.ends)
}

// errFakeStatement is what the fake server answers a statement naming "broken".
var errFakeStatement = errors.New("no such relation")

// errFakeRow is what reading past the rows of a statement naming "midway"
// answers.
var errFakeRow = errors.New("division by zero")

// fakeServer is a database/sql connector whose every query answers rows rows.
// It records the cursors it opened, so a test can tell what ended them.
type fakeServer struct {
	rows    int
	cursors []*fakeRows
}

func (s *fakeServer) Connect(context.Context) (sqldriver.Conn, error) { return &fakeConn{s}, nil }
func (*fakeServer) Driver() sqldriver.Driver                          { return nil }

type fakeConn struct{ server *fakeServer }

func (*fakeConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeConn) Close() error                           { return nil }
func (*fakeConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (*fakeConn) ExecContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Result, error) {
	if strings.Contains(query, "broken") {
		return nil, errFakeStatement
	}
	return sqldriver.RowsAffected(3), nil
}

func (c *fakeConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if strings.Contains(query, "broken") {
		return nil, errFakeStatement
	}
	rows := &fakeRows{ctx: ctx, total: c.server.rows}
	if strings.Contains(query, "midway") {
		rows.err = errFakeRow
	}
	c.server.cursors = append(c.server.cursors, rows)
	return rows, nil
}

// fakeRows answers total rows, then err or the result's end.
type fakeRows struct {
	ctx      context.Context
	total    int
	err      error
	read     int
	closed   bool
	closeErr error // the statement context's error when the cursor closed
}

func (*fakeRows) Columns() []string { return []string{"id", "note"} }

func (*fakeRows) ColumnTypeDatabaseTypeName(index int) string {
	return []string{"INT8", "TEXT"}[index]
}

func (r *fakeRows) Next(dest []sqldriver.Value) error {
	if r.read >= r.total {
		if r.err != nil {
			return r.err
		}
		return io.EOF
	}
	r.read++
	dest[0], dest[1] = int64(r.read), "note-"+strconv.Itoa(r.read)
	return nil
}

func (r *fakeRows) Close() error {
	if !r.closed {
		r.closed, r.closeErr = true, r.ctx.Err()
	}
	return nil
}

func openFakeSession(t *testing.T, server *fakeServer) driver.Session {
	t.Helper()
	db := sql.OpenDB(server)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	session, err := (&Driver{db: db}).Session(context.Background())
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// TestQueryStreamCancelsTheStatementOnAnAbort holds that a callback's error is
// the call's and cancels the statement before its cursor closes, so the rows
// left are not read; a result read to its end, or to its byte cap, is closed
// without a cancel.
func TestQueryStreamCancelsTheStatementOnAnAbort(t *testing.T) {
	stop := errors.New("stop")
	for _, tc := range []struct {
		name      string
		stream    streamRecorder
		opts      driver.QueryOptions
		batches   []int
		read      int
		failed    bool // the call returns the callback's error
		cancelled bool // and the statement was cancelled before its cursor closed
		truncated bool
	}{
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, failed: true, cancelled: true},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, batches: []int{512}, read: 512, failed: true, cancelled: true},
		{name: "OnResultEnd fails", stream: streamRecorder{endErr: stop}, batches: []int{512, 512, 176}, read: 1200, failed: true},
		{name: "the result ends", batches: []int{512, 512, 176}, read: 1200},
		{name: "the byte cap ends it", opts: driver.QueryOptions{MaxResultBytes: 1}, batches: []int{1}, read: 1, truncated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := &fakeServer{rows: 1200}
			err := driver.QueryStream(context.Background(), openFakeSession(t, server), "SELECT id, note FROM t", tc.opts, &tc.stream)
			require.Len(t, server.cursors, 1)
			cursor := server.cursors[0]
			require.True(t, cursor.closed)
			require.Equal(t, tc.read, cursor.read)
			require.Equal(t, tc.batches, tc.stream.batchSizes)
			if tc.cancelled {
				require.ErrorIs(t, cursor.closeErr, context.Canceled)
			} else {
				require.NoError(t, cursor.closeErr)
			}
			if tc.failed {
				require.ErrorIs(t, err, stop)
				return
			}
			require.NoError(t, err)
			require.Len(t, tc.stream.ends, 1)
			require.NoError(t, tc.stream.ends[0].Err)
			require.Equal(t, tc.truncated, tc.stream.ends[0].Truncated)
		})
	}
}

// TestQueryStreamReportsEachStatement holds each statement's index, text and
// end, and that a failing statement, outright or while its rows are read, ends
// the script. Query states the same results with a failed one's rows cleared.
func TestQueryStreamReportsEachStatement(t *testing.T) {
	for _, tc := range []struct {
		name   string
		script string
		err    error
		rows   int
	}{
		{name: "a statement refused", script: "UPDATE t SET id = 1; SELECT id FROM broken; SELECT 3", err: errFakeStatement},
		{name: "a statement failing midway", script: "UPDATE t SET id = 1; SELECT id FROM midway; SELECT 3", err: errFakeRow, rows: 512},
		{name: "a command refused", script: "UPDATE t SET id = 1; UPDATE broken SET id = 1; SELECT 3", err: errFakeStatement},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := openFakeSession(t, &fakeServer{rows: 600})
			stream := &streamRecorder{}
			require.NoError(t, driver.QueryStream(context.Background(), session, tc.script, driver.QueryOptions{}, stream))
			require.Len(t, stream.headers, 2)
			require.Len(t, stream.ends, 2)
			require.Equal(t, 0, stream.headers[0].StatementIndex)
			require.Equal(t, 1, stream.headers[1].StatementIndex)
			require.Equal(t, int64(3), *stream.ends[0].AffectedRows)
			require.ErrorIs(t, stream.ends[1].Err, tc.err)
			require.Len(t, stream.rows, tc.rows)

			results, err := session.Query(context.Background(), tc.script, driver.QueryOptions{})
			require.NoError(t, err)
			require.Len(t, results, 2)
			require.Equal(t, stream.headers[0].Statement, results[0].Statement)
			require.Equal(t, stream.headers[1].Statement, results[1].Statement)
			require.ErrorIs(t, results[1].Err, tc.err)
			require.Empty(t, results[1].Columns)
			require.Empty(t, results[1].Rows)
		})
	}
}

// TestQueryStreamExplain holds that a plan is marked as one, and that a plan
// that failed is not.
func TestQueryStreamExplain(t *testing.T) {
	session := openFakeSession(t, &fakeServer{rows: 2})
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), session, "SELECT 1; SELECT id FROM broken", driver.QueryOptions{Explain: true}, stream))
	require.Len(t, stream.ends, 2)
	require.Equal(t, &driver.Plan{Format: "TEXT"}, stream.ends[0].Plan)
	require.ErrorIs(t, stream.ends[1].Err, errFakeStatement)
	require.Nil(t, stream.ends[1].Plan)
}
