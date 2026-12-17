package driver

import (
	"context"
	"errors"
	"io"
	"slices"
	"strconv"
	"testing"

	"cloud.google.com/go/bigquery"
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
const streamQuerySQL = "SELECT n AS id, CONCAT('val-', CAST(n AS STRING)) AS label FROM UNNEST(GENERATE_ARRAY(1, 1200)) AS n ORDER BY n"

// TestQueryStreamOverBatchSize streams a result of several batches from the
// service, and holds Session.Query to the same rows.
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
	require.NotNil(t, stream.ends[0].Plan, "the job that returned the rows states its plan")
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

// fakeClient answers every statement with the same rows, as a query or as a
// job. Only the calls a query makes are implemented.
type fakeClient struct {
	client
	ctx        context.Context
	statements []string
	rows       *fakeIterator
}

func (c *fakeClient) Read(ctx context.Context, _, statement string) (rowIterator, error) {
	c.ctx, c.statements = ctx, append(c.statements, statement)
	return c.rows, nil
}

func (c *fakeClient) Run(ctx context.Context, _, statement string) (job, error) {
	c.ctx, c.statements = ctx, append(c.statements, statement)
	return &fakeJob{rows: c.rows}, nil
}

type fakeJob struct {
	job
	rows *fakeIterator
}

func (*fakeJob) Wait(context.Context) (*jobStatus, error) {
	return &jobStatus{Stats: &bigquery.QueryStatistics{StatementType: "SCRIPT"}}, nil
}

func (j *fakeJob) Read(context.Context) (rowIterator, error) { return j.rows, nil }

// fakeIterator answers total rows, then err or the result's end.
type fakeIterator struct {
	total, read int
	err         error
}

func (*fakeIterator) Schema() bigquery.Schema {
	return bigquery.Schema{{Name: "id", Type: bigquery.IntegerFieldType}}
}

func (it *fakeIterator) Next() ([]bigquery.Value, error) {
	if it.read >= it.total {
		if it.err != nil {
			return nil, it.err
		}
		return nil, io.EOF
	}
	it.read++
	return []bigquery.Value{int64(it.read)}, nil
}

func (*fakeIterator) SourceJob() job { return nil }

// TestQueryStreamStopsReading holds how far each end reads the service's rows,
// for a query and for a job that answered rows, and that the call's context is
// released however it ends.
func TestQueryStreamStopsReading(t *testing.T) {
	stop := errors.New("stop")
	for _, tc := range []struct {
		name      string
		stream    streamRecorder
		opts      driver.QueryOptions
		read      int
		batches   []int
		err       error
		truncated bool
	}{
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, read: 1, err: stop},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, read: 512, batches: []int{512}, err: stop},
		{name: "OnResultEnd fails", stream: streamRecorder{endErr: stop}, read: 1200, batches: []int{512, 512, 176}, err: stop},
		{name: "the result ends", read: 1200, batches: []int{512, 512, 176}},
		{name: "the row limit ends it", opts: driver.QueryOptions{Limit: 600}, read: 600, batches: []int{512, 88}},
		{name: "the byte cap ends it", opts: driver.QueryOptions{MaxResultBytes: 1}, read: 1, batches: []int{1}, truncated: true},
		{name: "the row that meets both caps is not a cut", opts: driver.QueryOptions{Limit: 1, MaxResultBytes: 1}, read: 1, batches: []int{1}},
	} {
		for _, statement := range []string{"SELECT id FROM t", "CALL d.p()"} {
			t.Run(tc.name+"/"+statement, func(t *testing.T) {
				c := &fakeClient{rows: &fakeIterator{total: 1200}}
				stream := tc.stream
				err := driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, statement, tc.opts, &stream)
				require.ErrorIs(t, err, tc.err)
				require.Equal(t, tc.read, c.rows.read)
				require.Equal(t, tc.batches, stream.batchSizes)
				require.ErrorIs(t, c.ctx.Err(), context.Canceled)
				if tc.err == nil {
					require.Equal(t, tc.truncated, stream.ends[0].Truncated)
				}
			})
		}
	}
}

// TestQueryStreamFailureMidway holds that a query failing while its rows are
// read ends its own result and the script, and that Query reports the text the
// caller wrote rather than the rewrite that ran.
func TestQueryStreamFailureMidway(t *testing.T) {
	boom := errors.New("the job's results are gone")
	const script = "SELECT id FROM t; SELECT 2"
	for _, total := range []int{0, 600} {
		c := &fakeClient{rows: &fakeIterator{total: total, err: boom}}
		stream := &streamRecorder{}
		require.NoError(t, driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, script, driver.QueryOptions{Limit: 1000}, stream))
		require.Len(t, c.statements, 1)
		require.Len(t, stream.headers, 1)
		require.Len(t, stream.ends, 1)
		require.ErrorIs(t, stream.ends[0].Err, boom)

		c = &fakeClient{rows: &fakeIterator{total: total, err: boom}}
		results, err := (&session{driver: &Driver{client: c}}).Query(context.Background(), script, driver.QueryOptions{Limit: 1000})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.Equal(t, "SELECT id FROM t", results[0].Statement)
		require.NotEqual(t, results[0].Statement, c.statements[0], "the limit rewrote the statement that ran")
		require.Empty(t, results[0].Columns)
		require.Empty(t, results[0].Rows)
	}
}
