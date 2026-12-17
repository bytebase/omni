package driver

import (
	"context"
	"errors"
	"fmt"
	"slices"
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

// insertNumbered fills a collection with count documents numbered from 1.
func insertNumbered(t *testing.T, d *Driver, collection string, count int) {
	t.Helper()
	documents := make([]string, count)
	for i := range documents {
		documents[i] = fmt.Sprintf(`{_id: %d, label: "val-%d"}`, i+1, i+1)
	}
	_, err := d.Execute(context.Background(), "db."+collection+".insertMany(["+strings.Join(documents, ", ")+"])", driver.ExecuteOptions{})
	require.NoError(t, err)
}

// TestQueryStreamOverBatchSize streams a find and an aggregate of several
// batches, and holds Session.Query to the same rows.
func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t, testDatabase)
	insertNumbered(t, d, "streamed", 1200)
	session, err := d.Session(ctx)
	require.NoError(t, err)

	for _, statement := range []string{
		"db.streamed.find().sort({_id: 1})",
		"db.streamed.aggregate([{$sort: {_id: 1}}])",
	} {
		stream := &streamRecorder{}
		require.NoError(t, driver.QueryStream(ctx, session, statement, driver.QueryOptions{}, stream))
		require.Equal(t, []int{512, 512, 176}, stream.batchSizes)
		require.Len(t, stream.ends, 1)
		require.NoError(t, stream.ends[0].Err)
		require.False(t, stream.ends[0].Truncated)
		for i, row := range stream.rows {
			require.Equal(t, []driver.Value{{Kind: driver.String, String: fmt.Sprintf(`{"_id":%d,"label":"val-%d"}`, i+1, i+1)}}, row)
		}

		results, err := session.Query(ctx, statement, driver.QueryOptions{})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.NoError(t, results[0].Err)
		require.Equal(t, stream.headers[0].Columns, results[0].Columns)
		require.Equal(t, stream.rows, results[0].Rows)
	}
}

// valuesClient answers every statement with total numbers, then err. Only
// Stream is implemented.
type valuesClient struct {
	client
	total, read int
	err         error
}

func (c *valuesClient) Stream(_ context.Context, _, _ string, _ int64, each func(value any) error) error {
	for c.read < c.total {
		c.read++
		if err := each(int32(c.read)); err != nil {
			return err
		}
	}
	return c.err
}

// TestQueryStreamStopsReading holds how far each end reads the server's answer.
func TestQueryStreamStopsReading(t *testing.T) {
	stop, boom := errors.New("stop"), errors.New("cursor killed")
	for _, tc := range []struct {
		name         string
		stream       streamRecorder
		opts         driver.QueryOptions
		statementErr error
		read         int
		batches      []int
		err          error
		truncated    bool
	}{
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, err: stop},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, read: 512, batches: []int{512}, err: stop},
		{name: "OnResultEnd fails", stream: streamRecorder{endErr: stop}, read: 1200, batches: []int{512, 512, 176}, err: stop},
		{name: "the result ends", read: 1200, batches: []int{512, 512, 176}},
		{name: "the byte cap ends it", opts: driver.QueryOptions{MaxResultBytes: 1}, read: 1, batches: []int{1}, truncated: true},
		{name: "the statement fails", statementErr: boom, read: 1200, batches: []int{512, 512}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &valuesClient{total: 1200, err: tc.statementErr}
			err := driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, "db.c.find()", tc.opts, &tc.stream)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.read, c.read)
			require.Equal(t, tc.batches, tc.stream.batchSizes)
			if tc.err == nil {
				require.Len(t, tc.stream.ends, 1)
				require.ErrorIs(t, tc.stream.ends[0].Err, tc.statementErr)
				require.Equal(t, tc.truncated, tc.stream.ends[0].Truncated)
			}
		})
	}
}
