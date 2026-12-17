package driver

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"testing"

	sppb "cloud.google.com/go/spanner/apiv1/spannerpb"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"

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

type fakeSpannerClient struct {
	client
	readStatements []string
	readFn         func(ctx context.Context, statement string) (RowIterator, error)
	ddlFn          func(ctx context.Context, database string, statements []string) error
	updateFn       func(ctx context.Context, statement string) (int64, error)
	analyzeFn      func(ctx context.Context, statement string, readWrite bool) (*sppb.QueryPlan, error)
}

func (f *fakeSpannerClient) Read(ctx context.Context, statement string) (RowIterator, error) {
	f.readStatements = append(f.readStatements, statement)
	return f.readFn(ctx, statement)
}

func (f *fakeSpannerClient) UpdateDatabaseDdl(ctx context.Context, database string, statements []string) error {
	return f.ddlFn(ctx, database, statements)
}

func (f *fakeSpannerClient) Update(ctx context.Context, statement string) (int64, error) {
	return f.updateFn(ctx, statement)
}

func (f *fakeSpannerClient) AnalyzeQuery(ctx context.Context, statement string, readWrite bool) (*sppb.QueryPlan, error) {
	return f.analyzeFn(ctx, statement, readWrite)
}

type fakeRowIterator struct {
	ctx               context.Context
	columns           []Column
	rows              [][]Cell
	errAfter          int
	err               error
	nextCalls         int
	stopCalls         int
	ctxCanceledAtStop bool
}

func (it *fakeRowIterator) Columns() []Column { return it.columns }

func (it *fakeRowIterator) Next() ([]Cell, error) {
	it.nextCalls++
	if it.err != nil && it.nextCalls == it.errAfter+1 {
		return nil, it.err
	}
	idx := it.nextCalls - 1
	if idx >= len(it.rows) {
		return nil, io.EOF
	}
	return it.rows[idx], nil
}

func (it *fakeRowIterator) Stop() {
	it.stopCalls++
	if it.ctx != nil && errors.Is(it.ctx.Err(), context.Canceled) {
		it.ctxCanceledAtStop = true
	}
}

func spannerIntRow(n int) []Cell {
	intType := &sppb.Type{Code: sppb.TypeCode_INT64}
	strType := &sppb.Type{Code: sppb.TypeCode_STRING}
	bytesType := &sppb.Type{Code: sppb.TypeCode_BYTES}
	return []Cell{
		{Type: intType, Value: structpb.NewStringValue(strconv.Itoa(n))},
		{Type: strType, Value: structpb.NewStringValue(fmt.Sprintf("val-%d", n))},
		{Type: bytesType, Value: structpb.NewStringValue(base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("bin-%d", n))))},
	}
}

func TestQueryStreamErrorStatementParity(t *testing.T) {
	intCols := []Column{{Name: "Id", Type: &sppb.Type{Code: sppb.TypeCode_INT64}}}
	structCols := []Column{{Name: "s", Type: &sppb.Type{Code: sppb.TypeCode_STRUCT}}}

	t.Run("Read error under Limit keeps un-rewritten Statement", func(t *testing.T) {
		boom := errors.New("table not found")
		fc := &fakeSpannerClient{
			readFn: func(_ context.Context, _ string) (RowIterator, error) {
				return nil, boom
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT * FROM Missing", driver.QueryOptions{Limit: 10})
		require.NoError(t, err)
		require.Equal(t, []string{"SELECT * FROM Missing LIMIT 10"}, fc.readStatements)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.Equal(t, "SELECT * FROM Missing", results[0].Statement)
	})

	t.Run("first Next error under Limit keeps un-rewritten Statement", func(t *testing.T) {
		boom := errors.New("permission denied")
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				return &fakeRowIterator{ctx: ctx, columns: intCols, errAfter: 0, err: boom}, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT Id FROM Missing", driver.QueryOptions{Limit: 5})
		require.NoError(t, err)
		require.Equal(t, []string{"SELECT Id FROM Missing LIMIT 5"}, fc.readStatements)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.Equal(t, "SELECT Id FROM Missing", results[0].Statement)
	})

	t.Run("STRUCT column refusal under Limit keeps un-rewritten Statement", func(t *testing.T) {
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				return &fakeRowIterator{ctx: ctx, columns: structCols}, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT STRUCT(1) AS s", driver.QueryOptions{Limit: 5})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.EqualError(t, results[0].Err, "spanner STRUCT type is not supported")
		require.Equal(t, "SELECT STRUCT(1) AS s", results[0].Statement)
	})

	t.Run("mid-stream error under Limit keeps un-rewritten Statement in Session.Query", func(t *testing.T) {
		boom := errors.New("division by zero")
		row1 := []Cell{{Type: intCols[0].Type, Value: structpb.NewStringValue("1")}}
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				return &fakeRowIterator{ctx: ctx, columns: intCols, rows: [][]Cell{row1}, errAfter: 1, err: boom}, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT Id FROM Singers", driver.QueryOptions{Limit: 10})
		require.NoError(t, err)
		require.Equal(t, []string{"SELECT Id FROM Singers LIMIT 10"}, fc.readStatements)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].Err, boom)
		require.Equal(t, "SELECT Id FROM Singers", results[0].Statement)
		require.Nil(t, results[0].Columns)
		require.Nil(t, results[0].Rows)
	})

	t.Run("successful query under Limit reports rewritten Statement", func(t *testing.T) {
		row1 := []Cell{{Type: intCols[0].Type, Value: structpb.NewStringValue("1")}}
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				return &fakeRowIterator{ctx: ctx, columns: intCols, rows: [][]Cell{row1}}, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		results, err := sess.Query(context.Background(), "SELECT Id FROM Singers", driver.QueryOptions{Limit: 10})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.NoError(t, results[0].Err)
		require.Equal(t, "SELECT Id FROM Singers LIMIT 10", results[0].Statement)
	})
}

func TestQueryStreamLifecycleAndAbort(t *testing.T) {
	cols := []Column{
		{Name: "n", Type: &sppb.Type{Code: sppb.TypeCode_INT64}},
		{Name: "label", Type: &sppb.Type{Code: sppb.TypeCode_STRING}},
		{Name: "bin", Type: &sppb.Type{Code: sppb.TypeCode_BYTES}},
	}
	makeRows := func(count int) [][]Cell {
		rows := make([][]Cell, count)
		for i := range count {
			rows[i] = spannerIntRow(i + 1)
		}
		return rows
	}

	t.Run("OnResultStart abort cancels stmtCtx before Stop and stops draining", func(t *testing.T) {
		sentinel := errors.New("start abort")
		var iter *fakeRowIterator
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				iter = &fakeRowIterator{ctx: ctx, columns: cols, rows: makeRows(10)}
				return iter, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{startErrAt: 1, startErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT 1; SELECT 2", driver.QueryOptions{}, rec)
		require.ErrorIs(t, err, sentinel)
		require.Equal(t, []string{"start"}, rec.events)
		require.Len(t, fc.readStatements, 1)
		require.Equal(t, 1, iter.nextCalls, "only first row read to discover columns")
		require.Equal(t, 1, iter.stopCalls)
		require.True(t, iter.ctxCanceledAtStop, "stmtCtx must be canceled before iter.Stop()")
	})

	t.Run("OnRows abort cancels stmtCtx before Stop and stops after batch 1", func(t *testing.T) {
		sentinel := errors.New("rows abort")
		var iter *fakeRowIterator
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				iter = &fakeRowIterator{ctx: ctx, columns: cols, rows: makeRows(1200)}
				return iter, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
		err := sess.QueryStream(context.Background(), "SELECT 1; SELECT 2", driver.QueryOptions{}, rec)
		require.ErrorIs(t, err, sentinel)
		require.Equal(t, []string{"start", "rows"}, rec.events)
		require.Equal(t, []int{driver.DefaultStreamBatchRows}, rec.batchSizes)
		require.Len(t, fc.readStatements, 1)
		require.Equal(t, driver.DefaultStreamBatchRows, iter.nextCalls, "must stop draining immediately after batch 1")
		require.Equal(t, 1, iter.stopCalls)
		require.True(t, iter.ctxCanceledAtStop, "stmtCtx must be canceled before iter.Stop()")
	})

	t.Run("MaxResultBytes stops cleanly without canceling stmtCtx before Stop", func(t *testing.T) {
		driverCols := []driver.Column{
			{Name: "n", TypeName: "INT64"},
			{Name: "label", TypeName: "STRING"},
			{Name: "bin", TypeName: "BYTES"},
		}
		byteCap := driver.HeaderByteSize(driverCols) + driver.RowByteSize([]driver.Value{
			{Kind: driver.Int64, Int64: 1},
			{Kind: driver.String, String: "val-1"},
			{Kind: driver.Bytes, Bytes: []byte("bin-1")},
		})

		var iter *fakeRowIterator
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				iter = &fakeRowIterator{ctx: ctx, columns: cols, rows: makeRows(100)}
				return iter, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT 1", driver.QueryOptions{MaxResultBytes: byteCap}, rec)
		require.NoError(t, err)
		require.Equal(t, []string{"start", "rows", "end"}, rec.events)
		require.True(t, rec.ends[0].Truncated)
		require.NoError(t, rec.ends[0].Err)
		require.Len(t, rec.rows, 2)
		require.Equal(t, 2, iter.nextCalls)
		require.Equal(t, 1, iter.stopCalls)
		require.False(t, iter.ctxCanceledAtStop, "normal truncation must stop cleanly without canceling stmtCtx first")
	})

	t.Run("Limit stops cleanly without canceling stmtCtx before Stop", func(t *testing.T) {
		var iter *fakeRowIterator
		fc := &fakeSpannerClient{
			readFn: func(ctx context.Context, _ string) (RowIterator, error) {
				iter = &fakeRowIterator{ctx: ctx, columns: cols, rows: makeRows(10)}
				return iter, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT n FROM t LIMIT CAST(10 AS INT64)", driver.QueryOptions{Limit: 3}, rec)
		require.NoError(t, err)
		require.Equal(t, []string{"start", "rows", "end"}, rec.events)
		require.False(t, rec.ends[0].Truncated)
		require.Len(t, rec.rows, 3)
		require.Equal(t, 3, iter.nextCalls)
		require.Equal(t, 1, iter.stopCalls)
		require.False(t, iter.ctxCanceledAtStop)
	})

	t.Run("Explain streams JSON plan and passes readWrite for DML", func(t *testing.T) {
		var gotReadWrite []bool
		fc := &fakeSpannerClient{
			analyzeFn: func(_ context.Context, _ string, readWrite bool) (*sppb.QueryPlan, error) {
				gotReadWrite = append(gotReadWrite, readWrite)
				return &sppb.QueryPlan{
					PlanNodes: []*sppb.PlanNode{{Index: 0, Kind: sppb.PlanNode_RELATIONAL, DisplayName: "Scan"}},
				}, nil
			},
		}
		sess := &session{driver: &Driver{client: fc}}
		rec := &streamRecorder{}
		err := sess.QueryStream(context.Background(), "SELECT 1; UPDATE t SET a = 1 WHERE TRUE", driver.QueryOptions{Explain: true}, rec)
		require.NoError(t, err)
		require.Equal(t, []bool{false, true}, gotReadWrite)
		require.Equal(t, []string{"start", "rows", "end", "start", "rows", "end"}, rec.events)
		require.Equal(t, &driver.Plan{Format: "JSON"}, rec.ends[0].Plan)
		require.Equal(t, &driver.Plan{Format: "JSON"}, rec.ends[1].Plan)
		require.Equal(t, `{"planNodes":[{"index":0,"kind":"RELATIONAL","displayName":"Scan"}]}`, rec.rows[0][0].String)
	})
}

func TestQueryStreamOverBatchSize(t *testing.T) {
	const (
		wantRows = 1200
		stmt     = `SELECT n, FORMAT('val-%d', n), CAST(FORMAT('bin-%d', n) AS BYTES) FROM UNNEST(GENERATE_ARRAY(1, 1200)) AS n ORDER BY n`
	)

	d := openFixture(t, "query")
	defer d.Close()

	sess := sessionOf(t, d)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	opts := driver.QueryOptions{MaxResultBytes: maxResultBytes}
	rec := &streamRecorder{}
	err := streamSess.QueryStream(context.Background(), stmt, opts, rec)
	require.NoError(t, err)

	require.Len(t, rec.headers, 1)
	require.Equal(t, stmt, rec.headers[0].Statement)
	require.Len(t, rec.headers[0].Columns, 3)
	require.Equal(t, "INT64", rec.headers[0].Columns[0].TypeName)
	require.Equal(t, "STRING", rec.headers[0].Columns[1].TypeName)
	require.Equal(t, "BYTES", rec.headers[0].Columns[2].TypeName)
	require.Equal(t, []int{512, 512, 176}, rec.batchSizes)
	require.Equal(t, []string{"start", "rows", "rows", "rows", "end"}, rec.events)
	require.Len(t, rec.ends, 1)
	require.NoError(t, rec.ends[0].Err)
	require.False(t, rec.ends[0].Truncated)
	require.Len(t, rec.rows, wantRows)

	for i, row := range rec.rows {
		n := i + 1
		require.Len(t, row, 3, "row %d", n)
		require.Equal(t, driver.Value{Kind: driver.Int64, Int64: int64(n)}, row[0], "row %d n", n)
		require.Equal(t, driver.Value{Kind: driver.String, String: fmt.Sprintf("val-%d", n)}, row[1], "row %d string", n)
		require.Equal(t, driver.Value{Kind: driver.Bytes, Bytes: []byte(fmt.Sprintf("bin-%d", n))}, row[2], "row %d bytes", n)
	}

	results, err := sess.Query(context.Background(), stmt, opts)
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.False(t, results[0].Truncated)
	require.Equal(t, rec.headers[0].Columns, results[0].Columns)
	require.Equal(t, rec.rows, results[0].Rows)
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	const stmt = `SELECT n, FORMAT('val-%d', n), CAST(FORMAT('bin-%d', n) AS BYTES) FROM UNNEST(GENERATE_ARRAY(1, 1200)) AS n ORDER BY n`

	d := openFixture(t, "query")
	defer d.Close()

	sess := sessionOf(t, d)
	streamSess, ok := sess.(driver.StreamSession)
	require.True(t, ok)

	sentinel := errors.New("abort after first batch")
	rec := &streamRecorder{rowsErrAt: 1, rowsErr: sentinel}
	err := streamSess.QueryStream(context.Background(), stmt, driver.QueryOptions{MaxResultBytes: maxResultBytes}, rec)
	require.ErrorIs(t, err, sentinel)
	require.Equal(t, []string{"start", "rows"}, rec.events)
	require.Equal(t, []int{driver.DefaultStreamBatchRows}, rec.batchSizes)
	require.Equal(t, 1, rec.rowsCalls)
	require.Equal(t, 0, rec.endCalls)
	require.Len(t, rec.rows, driver.DefaultStreamBatchRows)
	for i, row := range rec.rows {
		n := i + 1
		require.Equal(t, int64(n), row[0].Int64)
		require.Equal(t, fmt.Sprintf("val-%d", n), row[1].String)
		require.Equal(t, []byte(fmt.Sprintf("bin-%d", n)), row[2].Bytes)
	}

	// The same session remains usable for both QueryStream and Query after abort.
	followUp := `SELECT Id, FirstName FROM Singers ORDER BY Id`
	followRec := &streamRecorder{}
	err = streamSess.QueryStream(context.Background(), followUp, driver.QueryOptions{MaxResultBytes: maxResultBytes}, followRec)
	require.NoError(t, err)
	require.Equal(t, []string{"start", "rows", "end"}, followRec.events)
	require.Len(t, followRec.ends, 1)
	require.NoError(t, followRec.ends[0].Err)
	require.Len(t, followRec.rows, 3)

	results, err := sess.Query(context.Background(), followUp, driver.QueryOptions{MaxResultBytes: maxResultBytes})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)
	require.Equal(t, followRec.rows, results[0].Rows)
}
