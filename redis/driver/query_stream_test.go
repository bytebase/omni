package driver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/redis/internal/testcontainer"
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

// TestQueryStreamOverBatchSize streams an array of several batches from the
// server, and holds Session.Query to the same rows.
func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t, testcontainer.Login{}, "0")
	items := make([]string, 1200)
	for i := range items {
		items[i] = fmt.Sprintf("val-%d", i+1)
	}
	_, err := d.Execute(ctx, "RPUSH streamed "+strings.Join(items, " "), driver.ExecuteOptions{})
	require.NoError(t, err)
	session, err := d.Session(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, session.Close()) }()

	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(ctx, session, "LRANGE streamed 0 -1", driver.QueryOptions{}, stream))
	require.Equal(t, []int{512, 512, 176}, stream.batchSizes)
	require.Len(t, stream.ends, 1)
	require.NoError(t, stream.ends[0].Err)
	for i, row := range stream.rows {
		require.Equal(t, []driver.Value{
			{Kind: driver.Int32, Int64: int64(i + 1)},
			{Kind: driver.String, String: "val-" + strconv.Itoa(i+1)},
		}, row)
	}

	results, err := session.Query(ctx, "LRANGE streamed 0 -1", driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, stream.headers[0].Columns, results[0].Columns)
	require.Equal(t, stream.rows, results[0].Rows)
}

// TestQueryStreamCallbackAbort holds that a callback's error is the call's, and
// that no command after the one it refused is sent.
func TestQueryStreamCallbackAbort(t *testing.T) {
	stop := errors.New("stop")
	for _, stream := range []*streamRecorder{{startErr: stop}, {rowsErr: stop}, {endErr: stop}} {
		c := &scriptClient{answers: []any{"a", "b"}, errs: []error{nil, nil}, failAt: 2}
		session, err := (&Driver{client: c}).Session(context.Background())
		require.NoError(t, err)
		require.ErrorIs(t, driver.QueryStream(context.Background(), session, "PING\nPING", driver.QueryOptions{}, stream), stop)
		require.Equal(t, 1, c.sent)
		require.Len(t, stream.headers, 1)
	}
}

// TestQueryStreamAllNodesDeliversNoRowOfARefusedCommand holds that a command one
// node refused delivers none of the other nodes' rows.
func TestQueryStreamAllNodesDeliversNoRowOfARefusedCommand(t *testing.T) {
	refused := errors.New("ERR unknown command")
	c := &shardClient{answers: [][]any{{"a"}, {"b"}}, errs: [][]error{{nil}, {refused}}}
	session, err := (&Driver{client: c}).Session(context.Background())
	require.NoError(t, err)
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), session, "DBSIZE", driver.QueryOptions{AllNodes: true}, stream))
	require.Empty(t, stream.rows)
	require.Len(t, stream.ends, 1)
	require.ErrorIs(t, stream.ends[0].Err, refused)
}
