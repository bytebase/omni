package driver

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cosmosdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

type streamRecorder struct {
	events     []string
	headers    []driver.ResultHeader
	batchSizes []int
	rows       [][]driver.Value
	ends       []driver.ResultEnd
	startErrAt int
	rowsErrAt  int
	endErrAt   int
	startErr   error
	rowsErr    error
	endErr     error
	startCalls int
	rowsCalls  int
	endCalls   int
}

func (r *streamRecorder) OnResultStart(h driver.ResultHeader) error {
	r.startCalls++
	r.events = append(r.events, "start")
	r.headers = append(r.headers, h)
	if r.startErr != nil && r.startCalls == r.startErrAt {
		return r.startErr
	}
	return nil
}

func (r *streamRecorder) OnRows(rows [][]driver.Value) error {
	r.rowsCalls++
	r.events = append(r.events, "rows")
	r.batchSizes = append(r.batchSizes, len(rows))
	for _, row := range rows {
		r.rows = append(r.rows, slices.Clone(row))
	}
	if r.rowsErr != nil && r.rowsCalls == r.rowsErrAt {
		return r.rowsErr
	}
	return nil
}

func (r *streamRecorder) OnResultEnd(end driver.ResultEnd) error {
	r.endCalls++
	r.events = append(r.events, "end")
	r.ends = append(r.ends, end)
	if r.endErr != nil && r.endCalls == r.endErrAt {
		return r.endErr
	}
	return nil
}

type fakeStreamingCosmosClient struct {
	Client
	streamFn func(ctx context.Context, req PageRequest, onPage func(items [][]byte) bool) (int, error)
	planFn   func(ctx context.Context, req PageRequest) ([]byte, error)
	requests []PageRequest
}

func (f *fakeStreamingCosmosClient) StreamPages(ctx context.Context, req PageRequest, onPage func(items [][]byte) bool) (int, error) {
	f.requests = append(f.requests, req)
	return f.streamFn(ctx, req, onPage)
}

func (f *fakeStreamingCosmosClient) Plan(ctx context.Context, req PageRequest) ([]byte, error) {
	f.requests = append(f.requests, req)
	return f.planFn(ctx, req)
}

func TestQueryStreamLifecycleAndErrors(t *testing.T) {
	t.Run("missing container returns pre-execution error", func(t *testing.T) {
		sess := &session{driver: &Driver{}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT * FROM c", driver.QueryOptions{}, rec)
		require.ErrorContains(t, err, "container argument is required for CosmosDB")
		require.Empty(t, rec.events)
	})

	t.Run("cross-partition refusal on page 0 retries through engine and streams pages", func(t *testing.T) {
		fc := &fakeStreamingCosmosClient{
			streamFn: func(_ context.Context, req PageRequest, onPage func(items [][]byte) bool) (int, error) {
				if !req.Engine {
					return 0, gatewayRefusal()
				}
				if !onPage([][]byte{[]byte(`{"id":"1"}`)}) {
					return 1, nil
				}
				onPage([][]byte{[]byte(`{"id":"2"}`)})
				return 2, nil
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col"}, rec)
		require.NoError(t, err)
		require.Len(t, fc.requests, 2)
		require.False(t, fc.requests[0].Engine)
		require.True(t, fc.requests[1].Engine)
		require.Equal(t, []string{"start", "rows", "end"}, rec.events)
		require.Len(t, rec.rows, 2)
		require.Equal(t, `{"id":"1"}`, rec.rows[0][0].String)
		require.Equal(t, `{"id":"2"}`, rec.rows[1][0].String)
	})

	t.Run("mid-stream page error emits single start and end with error", func(t *testing.T) {
		boom := errors.New("page 2 failed")
		fc := &fakeStreamingCosmosClient{
			streamFn: func(_ context.Context, _ PageRequest, onPage func(items [][]byte) bool) (int, error) {
				onPage([][]byte{[]byte(`{"id":"1"}`)})
				return 1, boom
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT * FROM c; SELECT * FROM c", driver.QueryOptions{Schema: "col"}, rec)
		require.NoError(t, err)
		require.Len(t, fc.requests, 1)
		require.Equal(t, []string{"start", "end"}, rec.events)
		require.ErrorIs(t, rec.ends[0].Err, boom)
	})

	t.Run("callback errors abort immediately and stop paging", func(t *testing.T) {
		sentinel := errors.New("consumer abort")
		pagesDelivered := 0
		fc := &fakeStreamingCosmosClient{
			streamFn: func(_ context.Context, _ PageRequest, onPage func(items [][]byte) bool) (int, error) {
				page := make([][]byte, driver.DefaultStreamBatchRows)
				for i := range page {
					page[i] = []byte(`{"x":1}`)
				}
				pagesDelivered++
				if !onPage(page) {
					return 1, nil
				}
				pagesDelivered++
				onPage(page)
				return 2, nil
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}

		rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT * FROM c; SELECT * FROM c", driver.QueryOptions{Schema: "col"}, rec)
		require.ErrorIs(t, err, sentinel)
		require.Equal(t, 1, pagesDelivered, "must stop paging after OnRows error")
		require.Len(t, fc.requests, 1)
		require.Equal(t, []string{"start", "rows"}, rec.events)

		recStart := &streamRecorder{startErrAt: 1, startErr: sentinel}
		err = sess.QueryStream(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col"}, recStart)
		require.ErrorIs(t, err, sentinel)
		require.Equal(t, []string{"start"}, recStart.events)

		recEnd := &streamRecorder{endErrAt: 1, endErr: sentinel}
		err = sess.QueryStream(context.Background(), "SELECT * FROM c; SELECT * FROM c", driver.QueryOptions{Schema: "col"}, recEnd)
		require.ErrorIs(t, err, sentinel)
		require.Equal(t, []string{"start", "rows", "rows", "end"}, recEnd.events)
	})

	t.Run("MaxResultBytes stops paging on page 1 without fetching page 2", func(t *testing.T) {
		page1 := [][]byte{
			[]byte(`{"id":"1"}`),
			[]byte(`{"id":"2"}`),
			[]byte(`{"id":"3"}`),
		}
		limit := driver.HeaderByteSize(defaultResultColumns()) +
			driver.RowByteSize([]driver.Value{{Kind: driver.String, String: string(page1[0])}})

		pagesFetched := 0
		fc := &fakeStreamingCosmosClient{
			streamFn: func(_ context.Context, _ PageRequest, onPage func(items [][]byte) bool) (int, error) {
				pagesFetched++
				if !onPage(page1) {
					return 1, nil
				}
				pagesFetched++
				return 1, errors.New("page 2 must not be fetched after MaxResultBytes truncation")
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		opts := driver.QueryOptions{Schema: "col", MaxResultBytes: limit}

		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT * FROM c", opts, rec)
		require.NoError(t, err)
		require.Equal(t, 1, pagesFetched)
		require.Len(t, rec.ends, 1)
		require.NoError(t, rec.ends[0].Err)
		require.True(t, rec.ends[0].Truncated)
		require.Equal(t, [][]driver.Value{
			{{Kind: driver.String, String: `{"id":"1"}`}},
			{{Kind: driver.String, String: `{"id":"2"}`}},
		}, rec.rows)

		pagesFetched = 0
		results, err := sess.Query(context.Background(), "SELECT * FROM c", opts)
		require.NoError(t, err)
		require.Equal(t, 1, pagesFetched)
		require.Len(t, results, 1)
		require.NoError(t, results[0].Err)
		require.True(t, results[0].Truncated)
		require.Equal(t, rec.rows, results[0].Rows)
	})
}

func TestQueryErrorColumnsParity(t *testing.T) {
	wantCols := []driver.Column{{Name: "result", TypeName: "TEXT"}}

	t.Run("parse error preserves result column", func(t *testing.T) {
		sess := &session{driver: &Driver{client: &fakeStreamingCosmosClient{}, databaseName: "db"}}
		results, err := sess.Query(context.Background(), "SELECT FROM WHERE", driver.QueryOptions{Schema: "col"})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorContains(t, results[0].Err, "support simple SELECT statement for Cosmos DB engine only")
		require.Equal(t, wantCols, results[0].Columns)
		require.Empty(t, results[0].Rows)
	})

	t.Run("container-open error on query preserves result column", func(t *testing.T) {
		openErr := &containerOpenError{err: errors.New("invalid container")}
		fc := &fakeStreamingCosmosClient{
			streamFn: func(context.Context, PageRequest, func(items [][]byte) bool) (int, error) {
				return 0, openErr
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		results, err := sess.Query(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col"})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, openErr)
		require.Equal(t, wantCols, results[0].Columns)
		require.Empty(t, results[0].Rows)
	})

	t.Run("container-open error on explain preserves result column", func(t *testing.T) {
		openErr := &containerOpenError{err: errors.New("invalid container")}
		fc := &fakeStreamingCosmosClient{
			planFn: func(context.Context, PageRequest) ([]byte, error) {
				return nil, openErr
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		results, err := sess.Query(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col", Explain: true})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, openErr)
		require.Equal(t, wantCols, results[0].Columns)
		require.Nil(t, results[0].Plan)
		require.Empty(t, results[0].Rows)
	})

	t.Run("explain error preserves result column", func(t *testing.T) {
		planErr := errors.New("gateway plan failed")
		fc := &fakeStreamingCosmosClient{
			planFn: func(context.Context, PageRequest) ([]byte, error) {
				return nil, planErr
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		results, err := sess.Query(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col", Explain: true})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, planErr)
		require.ErrorContains(t, results[0].Err, "failed to read the query plan")
		require.Equal(t, wantCols, results[0].Columns)
		require.Nil(t, results[0].Plan)
		require.Empty(t, results[0].Rows)
	})

	t.Run("mid-paging error clears partial rows and preserves result column", func(t *testing.T) {
		boom := errors.New("page 2 failed")
		fc := &fakeStreamingCosmosClient{
			streamFn: func(_ context.Context, _ PageRequest, onPage func(items [][]byte) bool) (int, error) {
				// Deliver a full batch so OnRows flushes before page 2 fails.
				page := make([][]byte, driver.DefaultStreamBatchRows)
				for i := range page {
					page[i] = []byte(`{"id":"1"}`)
				}
				onPage(page)
				return 1, boom
			},
		}
		sess := &session{driver: &Driver{client: fc, databaseName: "db"}}
		results, err := sess.Query(context.Background(), "SELECT * FROM c", driver.QueryOptions{Schema: "col"})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.ErrorContains(t, results[0].Err, "failed to read more items")
		require.Equal(t, wantCols, results[0].Columns)
		require.Empty(t, results[0].Rows)
	})
}

func TestQueryStreamOverBatchSize(t *testing.T) {
	const (
		wantRows = 1200
		stmt     = "SELECT * FROM c WHERE c.seq < 1200"
	)

	d := newDriver(t)
	sess, err := d.Session(context.Background())
	require.NoError(t, err)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	opts := driver.QueryOptions{Schema: testcontainer.PagedContainer}
	rec := &streamRecorder{}
	err = streamSess.QueryStream(context.Background(), stmt, opts, rec)
	require.NoError(t, err)

	require.Len(t, rec.headers, 1)
	require.Equal(t, stmt, rec.headers[0].Statement)
	require.Equal(t, []driver.Column{{Name: "result", TypeName: "TEXT"}}, rec.headers[0].Columns)
	require.Equal(t, []int{512, 512, 176}, rec.batchSizes)
	require.Equal(t, []string{"start", "rows", "rows", "rows", "end"}, rec.events)
	require.Len(t, rec.ends, 1)
	require.NoError(t, rec.ends[0].Err)
	require.False(t, rec.ends[0].Truncated)
	require.Len(t, rec.rows, wantRows)

	seen := make([]bool, wantRows)
	for i, row := range rec.rows {
		require.Len(t, row, 1, "row %d", i)
		require.Equal(t, driver.String, row[0].Kind, "row %d", i)
		var doc struct {
			Seq *int `json:"seq"`
		}
		require.NoError(t, json.Unmarshal([]byte(row[0].String), &doc), "row %d: %s", i, row[0].String)
		require.NotNil(t, doc.Seq, "row %d missing seq", i)
		require.GreaterOrEqual(t, *doc.Seq, 0)
		require.Less(t, *doc.Seq, wantRows)
		require.False(t, seen[*doc.Seq], "duplicate seq %d (arena reuse corrupted cloned rows)", *doc.Seq)
		seen[*doc.Seq] = true
	}

	results, err := sess.Query(context.Background(), stmt, opts)
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, []driver.Column{{Name: "result", TypeName: "TEXT"}}, results[0].Columns)
	require.Equal(t, rec.rows, results[0].Rows)
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	const (
		limit = 1200
		stmt  = "SELECT * FROM c WHERE c.seq < 1200"
	)

	d := newDriver(t)
	sess, err := d.Session(context.Background())
	require.NoError(t, err)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	sentinel := errors.New("abort after first batch")
	rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
	err = streamSess.QueryStream(context.Background(), stmt, driver.QueryOptions{
		Schema: testcontainer.PagedContainer,
		Limit:  limit,
	}, rec)
	require.ErrorIs(t, err, sentinel)
	require.Equal(t, []string{"start", "rows"}, rec.events)
	require.Equal(t, []int{driver.DefaultStreamBatchRows}, rec.batchSizes)
	require.Equal(t, 1, rec.rowsCalls)
	require.Equal(t, 0, rec.endCalls)
	require.Len(t, rec.rows, driver.DefaultStreamBatchRows)

	// The same session remains usable for both QueryStream and Query after abort.
	followUp := `SELECT c.name FROM c WHERE c.country = "US"`
	followRec := &streamRecorder{}
	err = streamSess.QueryStream(context.Background(), followUp, driver.QueryOptions{
		Schema: testcontainer.CitiesContainer,
	}, followRec)
	require.NoError(t, err)
	require.Equal(t, []string{"start", "rows", "end"}, followRec.events)
	require.Len(t, followRec.ends, 1)
	require.NoError(t, followRec.ends[0].Err)
	require.Len(t, followRec.rows, testcontainer.CitiesPerCountry)

	results, err := sess.Query(context.Background(), followUp, driver.QueryOptions{
		Schema: testcontainer.CitiesContainer,
	})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, []driver.Column{{Name: "result", TypeName: "TEXT"}}, results[0].Columns)
	require.Equal(t, followRec.rows, results[0].Rows)
}
