package driver

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
	"github.com/stretchr/testify/require"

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

type fakeStreamCall struct {
	statement string
	pageSize  int
	pageState []byte
}

type fakeCassandraClient struct {
	calls    []fakeStreamCall
	streamFn func(ctx context.Context, statement string, pageSize int, pageState []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error)
}

func (f *fakeCassandraClient) Query(context.Context, string, int, []byte) ([]gocql.ColumnInfo, []gocql.RowData, []byte, error) {
	return nil, nil, nil, errors.New("unexpected Query call")
}

func (f *fakeCassandraClient) StreamPage(
	ctx context.Context,
	statement string,
	pageSize int,
	pageState []byte,
	onHeader func([]gocql.ColumnInfo) error,
	onRow func(gocql.RowData) (bool, error),
) ([]byte, error) {
	f.calls = append(f.calls, fakeStreamCall{
		statement: statement,
		pageSize:  pageSize,
		pageState: slices.Clone(pageState),
	})
	return f.streamFn(ctx, statement, pageSize, pageState, onHeader, onRow)
}

func (f *fakeCassandraClient) Exec(context.Context, string) error { return nil }
func (f *fakeCassandraClient) Close()                             {}

func TestQueryStreamBoundedPageSize(t *testing.T) {
	cols := []gocql.ColumnInfo{
		{Name: "id", TypeInfo: testType{typ: gocql.TypeInt}},
		{Name: "label", TypeInfo: testType{typ: gocql.TypeVarchar}},
	}

	t.Run("uncapped query uses bounded positive pageSize", func(t *testing.T) {
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, pageSize int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				require.Greater(t, pageSize, 0, "uncapped QueryStream must never pass pageSize=0")
				require.LessOrEqual(t, pageSize, maxCQLPageSize)
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				id := 1
				label := "a"
				_, err := onRow(gocql.RowData{Columns: []string{"id", "label"}, Values: []any{&id, &label}})
				return nil, err
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, label FROM t", driver.QueryOptions{}, rec)
		require.NoError(t, err)
		require.Len(t, fc.calls, 1)
		require.Equal(t, defaultStreamPageSize, fc.calls[0].pageSize)
		require.Len(t, rec.rows, 1)
	})

	t.Run("large Limit caps per-request CQL pageSize", func(t *testing.T) {
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, pageSize int, _ []byte, onHeader func([]gocql.ColumnInfo) error, _ func(gocql.RowData) (bool, error)) ([]byte, error) {
				require.Greater(t, pageSize, 0)
				require.LessOrEqual(t, pageSize, maxCQLPageSize)
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				return nil, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, label FROM t", driver.QueryOptions{Limit: 100_000}, rec)
		require.NoError(t, err)
		require.Len(t, fc.calls, 1)
		require.Equal(t, maxCQLPageSize, fc.calls[0].pageSize)
	})

	t.Run("multi-page Limit narrows final pageSize to remaining rows", func(t *testing.T) {
		const limit = maxCQLPageSize + 3
		pageNum := 0
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, pageSize int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				pageNum++
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				for i := range pageSize {
					id := (pageNum-1)*maxCQLPageSize + i + 1
					label := "x"
					cont, err := onRow(gocql.RowData{Columns: []string{"id", "label"}, Values: []any{&id, &label}})
					if err != nil {
						return nil, err
					}
					if !cont {
						return nil, nil
					}
				}
				return []byte("next"), nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, label FROM t", driver.QueryOptions{Limit: limit}, rec)
		require.NoError(t, err)
		require.Len(t, fc.calls, 2)
		require.Equal(t, maxCQLPageSize, fc.calls[0].pageSize)
		require.Equal(t, 3, fc.calls[1].pageSize)
		require.Len(t, rec.rows, limit)
	})

	t.Run("MaxResultBytes stops on page 1 without fetching page 2", func(t *testing.T) {
		driverCols := []driver.Column{
			{Name: "id", TypeName: "int"},
			{Name: "label", TypeName: "varchar"},
		}
		byteCap := driver.HeaderByteSize(driverCols) + driver.RowByteSize([]driver.Value{
			{Kind: driver.Int64, Int64: 1},
			{Kind: driver.String, String: "row-1"},
		})

		pagesFetched := 0
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				pagesFetched++
				if pagesFetched > 1 {
					return nil, errors.New("page 2 must not be fetched after MaxResultBytes truncation")
				}
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				for i := 1; i <= 5; i++ {
					id := i
					label := fmt.Sprintf("row-%d", i)
					cont, err := onRow(gocql.RowData{Columns: []string{"id", "label"}, Values: []any{&id, &label}})
					if err != nil {
						return nil, err
					}
					if !cont {
						return nil, nil
					}
				}
				return []byte("page-2"), nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		opts := driver.QueryOptions{MaxResultBytes: byteCap}

		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, label FROM t", opts, rec)
		require.NoError(t, err)
		require.Equal(t, 1, pagesFetched)
		require.Equal(t, pageSizeForACappedRead, fc.calls[0].pageSize)
		require.Len(t, rec.ends, 1)
		require.NoError(t, rec.ends[0].Err)
		require.True(t, rec.ends[0].Truncated)
		require.Len(t, rec.rows, 2)

		pagesFetched = 0
		results, err := sess.Query(context.Background(), "SELECT id, label FROM t", opts)
		require.NoError(t, err)
		require.Equal(t, 1, pagesFetched)
		require.Len(t, results, 1)
		require.NoError(t, results[0].Err)
		require.True(t, results[0].Truncated)
		require.Equal(t, rec.rows, results[0].Rows)
	})
}

func TestQueryStreamLifecycleAndAbort(t *testing.T) {
	cols := []gocql.ColumnInfo{
		{Name: "id", TypeInfo: testType{typ: gocql.TypeInt}},
		{Name: "payload", TypeInfo: testType{typ: gocql.TypeBlob}},
	}

	t.Run("Explain returns pre-execution error", func(t *testing.T) {
		sess := &session{driver: &Driver{}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id FROM t", driver.QueryOptions{Explain: true}, rec)
		require.EqualError(t, err, "Cassandra does not support EXPLAIN")
		require.Empty(t, rec.events)
	})

	t.Run("OnResultStart error cancels stmtCtx before StreamPage returns", func(t *testing.T) {
		sentinel := errors.New("start abort")
		ctxCanceledBeforeReturn := false
		fc := &fakeCassandraClient{
			streamFn: func(ctx context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, _ func(gocql.RowData) (bool, error)) ([]byte, error) {
				err := onHeader(cols)
				ctxCanceledBeforeReturn = errors.Is(ctx.Err(), context.Canceled)
				return nil, err
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{startErrAt: 1, startErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT id, payload FROM t; SELECT id, payload FROM t", driver.QueryOptions{}, rec)
		require.ErrorIs(t, err, sentinel)
		require.True(t, ctxCanceledBeforeReturn, "stmtCtx must be canceled before iterator close")
		require.Len(t, fc.calls, 1)
		require.Equal(t, []string{"start"}, rec.events)
	})

	t.Run("OnRows error cancels stmtCtx and stops before page 2", func(t *testing.T) {
		sentinel := errors.New("rows abort")
		ctxCanceledBeforeReturn := false
		pagesFetched := 0
		fc := &fakeCassandraClient{
			streamFn: func(ctx context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				pagesFetched++
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				for i := 1; i <= driver.DefaultStreamBatchRows+5; i++ {
					id := i
					blob := []byte{byte(i)}
					cont, err := onRow(gocql.RowData{Columns: []string{"id", "payload"}, Values: []any{&id, &blob}})
					if err != nil {
						ctxCanceledBeforeReturn = errors.Is(ctx.Err(), context.Canceled)
						return nil, err
					}
					if !cont {
						return nil, nil
					}
				}
				return []byte("page-2"), nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT id, payload FROM t; SELECT id, payload FROM t", driver.QueryOptions{}, rec)
		require.ErrorIs(t, err, sentinel)
		require.True(t, ctxCanceledBeforeReturn, "stmtCtx must be canceled before iterator close")
		require.Equal(t, 1, pagesFetched)
		require.Len(t, fc.calls, 1)
		require.Equal(t, []string{"start", "rows"}, rec.events)
		require.Equal(t, []int{driver.DefaultStreamBatchRows}, rec.batchSizes)
	})

	t.Run("OnResultEnd error stops before next statement", func(t *testing.T) {
		sentinel := errors.New("end abort")
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				id := 1
				blob := []byte("ok")
				_, err := onRow(gocql.RowData{Columns: []string{"id", "payload"}, Values: []any{&id, &blob}})
				return nil, err
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{endErrAt: 1, endErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT id, payload FROM t; SELECT id, payload FROM t", driver.QueryOptions{}, rec)
		require.ErrorIs(t, err, sentinel)
		require.Len(t, fc.calls, 1)
		require.Equal(t, []string{"start", "rows", "end"}, rec.events)
	})

	t.Run("mid-stream page 2 error reports error once and clears materialized rows", func(t *testing.T) {
		boom := errors.New("page 2 failed")
		page := 0
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				page++
				if page == 2 {
					return nil, boom
				}
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				for i := 1; i <= driver.DefaultStreamBatchRows; i++ {
					id := i
					blob := []byte("p1")
					if _, err := onRow(gocql.RowData{Columns: []string{"id", "payload"}, Values: []any{&id, &blob}}); err != nil {
						return nil, err
					}
				}
				return []byte("page-2"), nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, payload FROM t; SELECT id, payload FROM t", driver.QueryOptions{}, rec)
		require.NoError(t, err)
		require.Len(t, fc.calls, 2)
		require.Equal(t, []string{"start", "rows", "end"}, rec.events)
		require.ErrorIs(t, rec.ends[0].Err, boom)
		require.ErrorContains(t, rec.ends[0].Err, "failed to fetch row data")

		page = 0
		fc.calls = nil
		results, err := sess.Query(context.Background(), "SELECT id, payload FROM t; SELECT id, payload FROM t", driver.QueryOptions{})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.Nil(t, results[0].Columns)
		require.Nil(t, results[0].Rows)
	})

	t.Run("empty result set still emits columns", func(t *testing.T) {
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, _ func(gocql.RowData) (bool, error)) ([]byte, error) {
				return nil, onHeader(cols)
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT id, payload FROM t WHERE id = -1", driver.QueryOptions{}, rec)
		require.NoError(t, err)
		require.Equal(t, []string{"start", "end"}, rec.events)
		require.Equal(t, []driver.Column{
			{Name: "id", TypeName: "int"},
			{Name: "payload", TypeName: "blob"},
		}, rec.headers[0].Columns)
		require.NoError(t, rec.ends[0].Err)
	})

	t.Run("blob bytes do not alias across rows when client reuses buffer", func(t *testing.T) {
		shared := make([]byte, 8)
		fc := &fakeCassandraClient{
			streamFn: func(_ context.Context, _ string, _ int, _ []byte, onHeader func([]gocql.ColumnInfo) error, onRow func(gocql.RowData) (bool, error)) ([]byte, error) {
				if err := onHeader(cols); err != nil {
					return nil, err
				}
				for i := 1; i <= 5; i++ {
					id := i
					n := copy(shared, fmt.Sprintf("row-%04d", i))
					buf := shared[:n]
					if _, err := onRow(gocql.RowData{Columns: []string{"id", "payload"}, Values: []any{&id, &buf}}); err != nil {
						return nil, err
					}
				}
				return nil, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT id, payload FROM t", driver.QueryOptions{})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Len(t, results[0].Rows, 5)
		for i, row := range results[0].Rows {
			require.Equal(t, fmt.Sprintf("row-%04d", i+1), string(row[1].Bytes))
		}
	})
}

func seedStreamTable(t *testing.T, d *Driver, rowCount int) {
	t.Helper()
	var script strings.Builder
	script.WriteString(`CREATE TABLE omni_stream (
	part int,
	seq int,
	label text,
	payload blob,
	PRIMARY KEY ((part), seq)
) WITH CLUSTERING ORDER BY (seq ASC);
`)
	const batchRows = 50
	for start := 1; start <= rowCount; start += batchRows {
		end := min(start+batchRows-1, rowCount)
		script.WriteString("BEGIN UNLOGGED BATCH\n")
		for seq := start; seq <= end; seq++ {
			payloadHex := hex.EncodeToString([]byte(fmt.Sprintf("bin-%d", seq)))
			fmt.Fprintf(&script, "INSERT INTO omni_stream (part, seq, label, payload) VALUES (1, %d, 'val-%d', 0x%s);\n", seq, seq, payloadHex)
		}
		script.WriteString("APPLY BATCH;\n")
	}
	executeCorpus(t, d, script.String())
}

func TestQueryStreamOverBatchSize(t *testing.T) {
	const (
		wantRows = 1200
		stmt     = "SELECT seq, label, payload FROM omni_stream WHERE part = 1"
	)

	d := openPagedDriver(t)
	seedStreamTable(t, d, wantRows)
	sess := openSession(t, d)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	rec := &streamRecorder{}
	err := streamSess.QueryStream(context.Background(), stmt, driver.QueryOptions{}, rec)
	require.NoError(t, err)

	wantCols := []driver.Column{
		{Name: "seq", TypeName: "int"},
		{Name: "label", TypeName: "varchar"},
		{Name: "payload", TypeName: "blob"},
	}
	require.Len(t, rec.headers, 1)
	require.Equal(t, stmt, rec.headers[0].Statement)
	require.Equal(t, wantCols, rec.headers[0].Columns)
	require.Equal(t, []int{512, 512, 176}, rec.batchSizes)
	require.Equal(t, []string{"start", "rows", "rows", "rows", "end"}, rec.events)
	require.Len(t, rec.ends, 1)
	require.NoError(t, rec.ends[0].Err)
	require.False(t, rec.ends[0].Truncated)
	require.Len(t, rec.rows, wantRows)

	for i, row := range rec.rows {
		seq := i + 1
		require.Len(t, row, 3, "row %d", seq)
		require.Equal(t, driver.Value{Kind: driver.Int64, Int64: int64(seq)}, row[0], "row %d seq", seq)
		require.Equal(t, driver.Value{Kind: driver.String, String: fmt.Sprintf("val-%d", seq)}, row[1], "row %d label", seq)
		require.Equal(t, driver.Value{Kind: driver.Bytes, Bytes: []byte(fmt.Sprintf("bin-%d", seq))}, row[2], "row %d payload", seq)
	}

	results, err := sess.Query(context.Background(), stmt, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.False(t, results[0].Truncated)
	require.Equal(t, wantCols, results[0].Columns)
	require.Equal(t, rec.rows, results[0].Rows)
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	const (
		wantRows = 1200
		stmt     = "SELECT seq, label, payload FROM omni_stream WHERE part = 1"
	)

	d := openPagedDriver(t)
	seedStreamTable(t, d, wantRows)
	sess := openSession(t, d)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	sentinel := errors.New("abort after first batch")
	rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
	err := streamSess.QueryStream(context.Background(), stmt, driver.QueryOptions{}, rec)
	require.ErrorIs(t, err, sentinel)
	require.Equal(t, []string{"start", "rows"}, rec.events)
	require.Equal(t, []int{driver.DefaultStreamBatchRows}, rec.batchSizes)
	require.Equal(t, 1, rec.rowsCalls)
	require.Equal(t, 0, rec.endCalls)
	require.Len(t, rec.rows, driver.DefaultStreamBatchRows)
	for i, row := range rec.rows {
		seq := i + 1
		require.Equal(t, int64(seq), row[0].Int64)
		require.Equal(t, fmt.Sprintf("val-%d", seq), row[1].String)
		require.Equal(t, []byte(fmt.Sprintf("bin-%d", seq)), row[2].Bytes)
	}

	// The same session remains usable for both QueryStream and Query after abort.
	followUp := "SELECT seq, label, payload FROM omni_stream WHERE part = 1 AND seq <= 3"
	followRec := &streamRecorder{}
	err = streamSess.QueryStream(context.Background(), followUp, driver.QueryOptions{}, followRec)
	require.NoError(t, err)
	require.Equal(t, []string{"start", "rows", "end"}, followRec.events)
	require.Len(t, followRec.ends, 1)
	require.NoError(t, followRec.ends[0].Err)
	require.Len(t, followRec.rows, 3)

	results, err := sess.Query(context.Background(), followUp, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, followRec.rows, results[0].Rows)
}
