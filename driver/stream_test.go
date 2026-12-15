package driver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"
)

type plainSession struct {
	results []*Result
	err     error
	called  bool
}

func (s *plainSession) Query(_ context.Context, _ string, _ QueryOptions) ([]*Result, error) {
	s.called = true
	return s.results, s.err
}

func (s *plainSession) Close() error { return nil }

type mockStreamSession struct {
	fn           func(ctx context.Context, script string, opts QueryOptions, stream ResultStream) error
	queryCalled  bool
	streamCalled bool
}

func (s *mockStreamSession) Query(ctx context.Context, script string, opts QueryOptions) ([]*Result, error) {
	s.queryCalled = true
	return CollectResults(ctx, s, script, opts)
}

func (s *mockStreamSession) QueryStream(ctx context.Context, script string, opts QueryOptions, stream ResultStream) error {
	s.streamCalled = true
	return s.fn(ctx, script, opts, stream)
}

func (s *mockStreamSession) Close() error { return nil }

type recordingStream struct {
	events       []string
	headers      []ResultHeader
	batches      [][][]Value
	ends         []ResultEnd
	startErrAt   int
	rowsErrAt    int
	endErrAt     int
	startErr     error
	rowsErr      error
	endErr       error
	startCalls   int
	rowsCalls    int
	endCalls     int
	retainByCopy bool
}

func (r *recordingStream) OnResultStart(header ResultHeader) error {
	r.startCalls++
	r.events = append(r.events, "start")
	r.headers = append(r.headers, header)
	if r.startErr != nil && r.startCalls == r.startErrAt {
		return r.startErr
	}
	return nil
}

func (r *recordingStream) OnRows(rows [][]Value) error {
	r.rowsCalls++
	r.events = append(r.events, "rows")
	batch := make([][]Value, len(rows))
	for i, row := range rows {
		if r.retainByCopy {
			batch[i] = slices.Clone(row)
		} else {
			batch[i] = row
		}
	}
	r.batches = append(r.batches, batch)
	if r.rowsErr != nil && r.rowsCalls == r.rowsErrAt {
		return r.rowsErr
	}
	return nil
}

func (r *recordingStream) OnResultEnd(end ResultEnd) error {
	r.endCalls++
	r.events = append(r.events, "end")
	r.ends = append(r.ends, end)
	if r.endErr != nil && r.endCalls == r.endErrAt {
		return r.endErr
	}
	return nil
}

func TestQueryStreamFallbackPlainSession(t *testing.T) {
	affected := int64(3)
	rows := make([][]Value, DefaultStreamBatchRows+5)
	for i := range rows {
		rows[i] = []Value{{Kind: Int64, Int64: int64(i)}}
	}
	plan := &Plan{Format: "TEXT"}
	sess := &plainSession{
		results: []*Result{
			{
				Statement: "SELECT 1",
				Columns:   []Column{{Name: "n", TypeName: "INT8"}},
				Rows:      rows,
				Latency:   10 * time.Millisecond,
				Messages:  []Message{{Level: "NOTICE", Content: "hi"}},
				Plan:      plan,
			},
			{
				Statement:    "UPDATE t SET a = 1",
				AffectedRows: &affected,
				Latency:      5 * time.Millisecond,
			},
		},
	}

	rec := &recordingStream{retainByCopy: true}
	if err := QueryStream(context.Background(), sess, "script", QueryOptions{}, rec); err != nil {
		t.Fatalf("QueryStream = %v", err)
	}
	if !sess.called {
		t.Fatal("expected plainSession.Query to be called")
	}
	wantEvents := []string{"start", "rows", "rows", "end", "start", "end"}
	if !slices.Equal(rec.events, wantEvents) {
		t.Fatalf("events = %v, want %v", rec.events, wantEvents)
	}
	if len(rec.headers) != 2 || rec.headers[0].StatementIndex != 0 || rec.headers[1].StatementIndex != 1 {
		t.Fatalf("headers = %+v", rec.headers)
	}
	if len(rec.batches) != 2 || len(rec.batches[0]) != DefaultStreamBatchRows || len(rec.batches[1]) != 5 {
		t.Fatalf("batch sizes = %d, %d; want %d, 5", len(rec.batches[0]), len(rec.batches[1]), DefaultStreamBatchRows)
	}
	if rec.batches[1][4][0].Int64 != int64(DefaultStreamBatchRows+4) {
		t.Fatalf("last row = %+v", rec.batches[1][4])
	}
	if rec.ends[0].Plan != plan || len(rec.ends[0].Messages) != 1 {
		t.Fatalf("ends[0] = %+v", rec.ends[0])
	}
	if rec.ends[1].AffectedRows == nil || *rec.ends[1].AffectedRows != 3 {
		t.Fatalf("ends[1] = %+v", rec.ends[1])
	}
}

func TestQueryStreamDelegatesToStreamSession(t *testing.T) {
	ss := &mockStreamSession{
		fn: func(_ context.Context, _ string, _ QueryOptions, stream ResultStream) error {
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 0, Statement: "SELECT 1"}); err != nil {
				return err
			}
			return stream.OnResultEnd(ResultEnd{})
		},
	}
	rec := &recordingStream{}
	if err := QueryStream(context.Background(), ss, "SELECT 1", QueryOptions{}, rec); err != nil {
		t.Fatalf("QueryStream = %v", err)
	}
	if !ss.streamCalled || ss.queryCalled {
		t.Fatalf("streamCalled=%v queryCalled=%v, want true/false", ss.streamCalled, ss.queryCalled)
	}
	if !slices.Equal(rec.events, []string{"start", "end"}) {
		t.Fatalf("events = %v", rec.events)
	}
}

func TestCollectResultsClonesArenaAndOrdersExtraResults(t *testing.T) {
	ss := &mockStreamSession{
		fn: func(_ context.Context, _ string, _ QueryOptions, stream ResultStream) error {
			// Statement 0 emits two batches that reuse and overwrite the exact same backing array.
			cols := []Column{{Name: "v", TypeName: "INT8"}}
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 0, Statement: "CALL p()", Columns: cols}); err != nil {
				return err
			}
			arena := []Value{{Kind: Int64, Int64: 1}, {Kind: Int64, Int64: 2}}
			batch := [][]Value{arena[0:1], arena[1:2]}
			if err := stream.OnRows(batch); err != nil {
				return err
			}
			// Overwrite the arena in place before emitting batch 2.
			arena[0] = Value{Kind: Int64, Int64: 3}
			arena[1] = Value{Kind: Int64, Int64: 4}
			if err := stream.OnRows(batch); err != nil {
				return err
			}
			// Overwrite again after OnRows returns to ensure CollectResults didn't alias batch 2 either.
			arena[0] = Value{Kind: Int64, Int64: 999}
			arena[1] = Value{Kind: Int64, Int64: 999}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}

			// Extra result set from statement 0's procedure call.
			if err := stream.OnResultStart(ResultHeader{StatementIndex: ExtraResultStatement, Statement: "CALL p()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 100}}}); err != nil {
				return err
			}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}

			// Statement 1 runs after the procedure call.
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 1, Statement: "SELECT 2", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 200}}}); err != nil {
				return err
			}
			return stream.OnResultEnd(ResultEnd{})
		},
	}

	got, err := CollectResults(context.Background(), ss, "CALL p(); SELECT 2;", QueryOptions{})
	if err != nil {
		t.Fatalf("CollectResults = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(results) = %d, want 3", len(got))
	}
	// Statement results come first in order, then extra procedure result sets.
	if got[0].Statement != "CALL p()" || got[1].Statement != "SELECT 2" || got[2].Statement != "CALL p()" {
		t.Fatalf("ordering = [%q, %q, %q]", got[0].Statement, got[1].Statement, got[2].Statement)
	}
	wantStmt0 := []int64{1, 2, 3, 4}
	if len(got[0].Rows) != len(wantStmt0) {
		t.Fatalf("stmt0 rows = %+v, want %v", got[0].Rows, wantStmt0)
	}
	for i, want := range wantStmt0 {
		if got[0].Rows[i][0].Int64 != want {
			t.Fatalf("stmt0 row[%d] = %d, want %d (arena mutation leaked)", i, got[0].Rows[i][0].Int64, want)
		}
	}
	if got[1].Rows[0][0].Int64 != 200 || got[2].Rows[0][0].Int64 != 100 {
		t.Fatalf("stmt1=%+v extra=%+v", got[1].Rows, got[2].Rows)
	}
}

func TestCollectResultsClearsPartialColumnsAndRowsOnError(t *testing.T) {
	boom := errors.New("division by zero")
	ss := &mockStreamSession{
		fn: func(_ context.Context, _ string, _ QueryOptions, stream ResultStream) error {
			cols := []Column{{Name: "v", TypeName: "INT8"}}
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 0, Statement: "SELECT 1/x FROM t", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 1}}, {{Kind: Int64, Int64: 2}}}); err != nil {
				return err
			}
			return stream.OnResultEnd(ResultEnd{Err: boom, Latency: 7 * time.Millisecond})
		},
	}

	got, err := CollectResults(context.Background(), ss, "SELECT 1/x FROM t", QueryOptions{})
	if err != nil {
		t.Fatalf("CollectResults = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(got))
	}
	if !errors.Is(got[0].Err, boom) {
		t.Fatalf("Err = %v, want %v", got[0].Err, boom)
	}
	if got[0].Statement != "SELECT 1/x FROM t" || got[0].Latency != 7*time.Millisecond {
		t.Fatalf("Statement=%q Latency=%v", got[0].Statement, got[0].Latency)
	}
	if got[0].Columns != nil {
		t.Fatalf("Columns = %+v, want nil on error", got[0].Columns)
	}
	if got[0].Rows != nil {
		t.Fatalf("Rows = %+v, want nil on error", got[0].Rows)
	}
}

func TestCollectResultsFoldsFailedExtraResultOntoPrimaryStatement(t *testing.T) {
	boom := errors.New("late failure in extra result set")
	ss := &mockStreamSession{
		fn: func(_ context.Context, _ string, _ QueryOptions, stream ResultStream) error {
			cols := []Column{{Name: "v", TypeName: "INT8"}}
			// Statement 0: primary result + extra result set.
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 0, Statement: "CALL p_ok()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 1}}}); err != nil {
				return err
			}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}
			if err := stream.OnResultStart(ResultHeader{StatementIndex: ExtraResultStatement, Statement: "CALL p_ok()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 2}}, {{Kind: Int64, Int64: 3}}}); err != nil {
				return err
			}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}

			// Statement 1: primary result + extra set 1 + failing extra set 2.
			if err := stream.OnResultStart(ResultHeader{StatementIndex: 1, Statement: "CALL p_fail()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 10}}}); err != nil {
				return err
			}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}
			if err := stream.OnResultStart(ResultHeader{StatementIndex: ExtraResultStatement, Statement: "CALL p_fail()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 11}}}); err != nil {
				return err
			}
			if err := stream.OnResultEnd(ResultEnd{}); err != nil {
				return err
			}
			if err := stream.OnResultStart(ResultHeader{StatementIndex: ExtraResultStatement, Statement: "CALL p_fail()", Columns: cols}); err != nil {
				return err
			}
			if err := stream.OnRows([][]Value{{{Kind: Int64, Int64: 12}}}); err != nil {
				return err
			}
			return stream.OnResultEnd(ResultEnd{Err: boom, Latency: 9 * time.Millisecond})
		},
	}

	got, err := CollectResults(context.Background(), ss, "CALL p_ok(); CALL p_fail();", QueryOptions{})
	if err != nil {
		t.Fatalf("CollectResults = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(results) = %d, want 3 (%+v)", len(got), got)
	}
	if got[0].Statement != "CALL p_ok()" || got[0].Err != nil || len(got[0].Rows) != 1 || got[0].Rows[0][0].Int64 != 1 {
		t.Fatalf("got[0] = %+v, want statement 0 primary result", got[0])
	}
	if got[1].Statement != "CALL p_fail()" || !errors.Is(got[1].Err, boom) || got[1].Latency != 9*time.Millisecond || got[1].Columns != nil || got[1].Rows != nil {
		t.Fatalf("got[1] = %+v, want statement 1 folded error with nil Columns/Rows", got[1])
	}
	if got[2].Statement != "CALL p_ok()" || got[2].Err != nil || len(got[2].Rows) != 2 || got[2].Rows[0][0].Int64 != 2 || got[2].Rows[1][0].Int64 != 3 {
		t.Fatalf("got[2] = %+v, want statement 0 extra preserved", got[2])
	}
}

func TestQueryStreamCallbackErrorsPropagate(t *testing.T) {
	sentinel := errors.New("abort stream")
	sess := &plainSession{
		results: []*Result{
			{
				Statement: "SELECT 1",
				Columns:   []Column{{Name: "a", TypeName: "INT8"}},
				Rows:      [][]Value{{{Kind: Int64, Int64: 1}}},
			},
			{
				Statement: "SELECT 2",
				Columns:   []Column{{Name: "a", TypeName: "INT8"}},
				Rows:      [][]Value{{{Kind: Int64, Int64: 2}}},
			},
		},
	}

	t.Run("OnResultStart", func(t *testing.T) {
		rec := &recordingStream{startErrAt: 1, startErr: sentinel}
		err := QueryStream(context.Background(), sess, "", QueryOptions{}, rec)
		if !errors.Is(err, sentinel) {
			t.Fatalf("err = %v, want %v", err, sentinel)
		}
		if !slices.Equal(rec.events, []string{"start"}) {
			t.Fatalf("events = %v, want [start]", rec.events)
		}
	})

	t.Run("OnRows", func(t *testing.T) {
		rec := &recordingStream{rowsErrAt: 1, rowsErr: sentinel}
		err := QueryStream(context.Background(), sess, "", QueryOptions{}, rec)
		if !errors.Is(err, sentinel) {
			t.Fatalf("err = %v, want %v", err, sentinel)
		}
		if !slices.Equal(rec.events, []string{"start", "rows"}) {
			t.Fatalf("events = %v, want [start rows]", rec.events)
		}
	})

	t.Run("OnResultEnd", func(t *testing.T) {
		rec := &recordingStream{endErrAt: 1, endErr: sentinel}
		err := QueryStream(context.Background(), sess, "", QueryOptions{}, rec)
		if !errors.Is(err, sentinel) {
			t.Fatalf("err = %v, want %v", err, sentinel)
		}
		if !slices.Equal(rec.events, []string{"start", "rows", "end"}) {
			t.Fatalf("events = %v, want [start rows end]", rec.events)
		}
	})
}

func TestRowBatcherMaxResultBytesBoundary(t *testing.T) {
	cols := []Column{{Name: "s", TypeName: "TEXT"}}
	sampleRow := []Value{{Kind: String, String: "hello"}}
	headerSize := HeaderByteSize(cols)
	rowSize := RowByteSize(sampleRow)

	// Exact boundary for 2 rows: 2 rows fit without truncation, 3rd row triggers truncation.
	limit := headerSize + 2*rowSize
	rec := &recordingStream{retainByCopy: true}
	b := NewRowBatcher(cols, limit, rec)

	for i := range 5 {
		row := b.NextRow()
		row[0] = Value{Kind: String, String: "hello"}
		truncated, err := b.Commit()
		if err != nil {
			t.Fatalf("Commit(%d) = %v", i, err)
		}
		if i < 2 && truncated {
			t.Fatalf("row %d truncated unexpectedly at exact boundary", i)
		}
		if i == 2 {
			if !truncated || !b.Truncated() {
				t.Fatal("expected row 2 (+1 over exact 2-row boundary) to truncate")
			}
			break
		}
	}
	if err := b.Flush(); err != nil {
		t.Fatalf("Flush = %v", err)
	}
	// Triggering row is included (3 rows total), matching existing omni readRows semantics.
	if len(rec.batches) != 1 || len(rec.batches[0]) != 3 {
		t.Fatalf("batches = %d (len0=%d), want 1 batch of 3 rows", len(rec.batches), len(rec.batches[0]))
	}

	// Exact boundary with only 2 rows emitted: NOT truncated.
	recExact := &recordingStream{retainByCopy: true}
	bExact := NewRowBatcher(cols, limit, recExact)
	for range 2 {
		row := bExact.NextRow()
		row[0] = Value{Kind: String, String: "hello"}
		truncated, err := bExact.Commit()
		if err != nil || truncated {
			t.Fatalf("exact boundary Commit = (%v, %v), want (false, nil)", truncated, err)
		}
	}
	if err := bExact.Flush(); err != nil {
		t.Fatalf("Flush = %v", err)
	}
	if bExact.Truncated() {
		t.Fatal("exact boundary should not mark Truncated")
	}
	if len(recExact.batches) != 1 || len(recExact.batches[0]) != 2 {
		t.Fatalf("exact boundary batches = %+v", recExact.batches)
	}

	// limit - 1: row 2 (index 1) already exceeds limit by 1 byte -> truncates at 2 rows.
	recMinus1 := &recordingStream{retainByCopy: true}
	bMinus1 := NewRowBatcher(cols, limit-1, recMinus1)
	for i := range 3 {
		row := bMinus1.NextRow()
		row[0] = Value{Kind: String, String: "hello"}
		truncated, err := bMinus1.Commit()
		if err != nil {
			t.Fatalf("Commit(%d) = %v", i, err)
		}
		if i == 0 && truncated {
			t.Fatal("row 0 should not truncate at limit-1")
		}
		if i == 1 {
			if !truncated || !bMinus1.Truncated() {
				t.Fatal("row 1 should truncate at limit-1")
			}
			break
		}
	}
	if len(recMinus1.batches) != 1 || len(recMinus1.batches[0]) != 2 {
		t.Fatalf("limit-1 batches = %+v", recMinus1.batches)
	}
}

func TestRowBatcherZeroRowsAndZeroColumns(t *testing.T) {
	t.Run("zero rows allocates no arena", func(t *testing.T) {
		rec := &recordingStream{}
		b := NewRowBatcher([]Column{{Name: "a", TypeName: "INT8"}}, 100, rec)
		if err := b.Flush(); err != nil {
			t.Fatalf("Flush = %v", err)
		}
		if b.arena != nil || b.batch != nil {
			t.Fatal("expected lazy arena/batch to remain nil for zero-row result")
		}
		if len(rec.events) != 0 || b.Truncated() {
			t.Fatalf("events=%v truncated=%v", rec.events, b.Truncated())
		}
	})

	t.Run("zero columns with rows", func(t *testing.T) {
		rec := &recordingStream{retainByCopy: true}
		b := NewRowBatcher(nil, 0, rec)
		for range 3 {
			row := b.NextRow()
			if len(row) != 0 {
				t.Fatalf("len(row) = %d, want 0", len(row))
			}
			if truncated, err := b.Commit(); err != nil || truncated {
				t.Fatalf("Commit = (%v, %v)", truncated, err)
			}
		}
		if err := b.Flush(); err != nil {
			t.Fatalf("Flush = %v", err)
		}
		if b.arena != nil {
			t.Fatal("expected nil arena for zero-column result")
		}
		if len(rec.batches) != 1 || len(rec.batches[0]) != 3 {
			t.Fatalf("batches = %+v", rec.batches)
		}
	})
}

type discardStream struct{}

func (discardStream) OnResultStart(ResultHeader) error { return nil }
func (discardStream) OnRows([][]Value) error           { return nil }
func (discardStream) OnResultEnd(ResultEnd) error      { return nil }

func BenchmarkRowBatcher(b *testing.B) {
	cols := []Column{
		{Name: "id", TypeName: "INT8"},
		{Name: "name", TypeName: "TEXT"},
		{Name: "flag", TypeName: "BOOL"},
		{Name: "score", TypeName: "FLOAT8"},
	}
	batcher := NewRowBatcher(cols, 0, discardStream{})
	// Warm up the lazily-allocated arena with one batch so the benchmark
	// measures steady-state per-row allocations.
	for range DefaultStreamBatchRows {
		row := batcher.NextRow()
		row[0] = Value{Kind: Int64, Int64: 1}
		row[1] = Value{Kind: String, String: "alice"}
		row[2] = Value{Kind: Bool, Bool: true}
		row[3] = Value{Kind: Float64, Float64: 3.14}
		if _, err := batcher.Commit(); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		row := batcher.NextRow()
		row[0] = Value{Kind: Int64, Int64: int64(i)}
		row[1] = Value{Kind: String, String: "alice"}
		row[2] = Value{Kind: Bool, Bool: true}
		row[3] = Value{Kind: Float64, Float64: 3.14}
		if _, err := batcher.Commit(); err != nil {
			b.Fatal(err)
		}
	}
	if err := batcher.Flush(); err != nil {
		b.Fatal(err)
	}
}

func TestRowBatcherArenaGrowth(t *testing.T) {
	rowCounts := []int{1, 8, 9, 16, 33, 512, 513, 1500}
	wantCap := func(n int) int {
		if n >= DefaultStreamBatchRows {
			return DefaultStreamBatchRows
		}
		cap := initialStreamBatchRows
		for cap < n {
			cap = min(cap*2, DefaultStreamBatchRows)
		}
		return cap
	}

	cols := []Column{
		{Name: "id", TypeName: "INT8"},
		{Name: "label", TypeName: "TEXT"},
		{Name: "raw", TypeName: "BYTEA"},
	}

	for _, n := range rowCounts {
		t.Run(fmt.Sprintf("rows=%d", n), func(t *testing.T) {
			rec := &recordingStream{retainByCopy: true}
			b := NewRowBatcher(cols, 0, rec)
			for i := range n {
				row := b.NextRow()
				row[0] = Value{Kind: Int64, Int64: int64(i)}
				row[1] = Value{Kind: String, String: "row-" + strconv.Itoa(i)}
				row[2] = Value{Kind: Bytes, Bytes: []byte{byte(i), byte(i >> 8)}}
				if truncated, err := b.Commit(); err != nil || truncated {
					t.Fatalf("Commit(%d) = (%v, %v)", i, truncated, err)
				}
			}
			if err := b.Flush(); err != nil {
				t.Fatalf("Flush = %v", err)
			}
			if got, want := len(b.batch), wantCap(n); got != want {
				t.Fatalf("len(batch) = %d, want %d", got, want)
			}
			if got, want := len(b.arena), wantCap(n)*len(cols); got != want {
				t.Fatalf("len(arena) = %d, want %d", got, want)
			}

			var flat [][]Value
			for bi, batch := range rec.batches {
				wantLen := DefaultStreamBatchRows
				if bi == len(rec.batches)-1 && n%DefaultStreamBatchRows != 0 {
					wantLen = n % DefaultStreamBatchRows
				}
				if len(batch) != wantLen {
					t.Fatalf("batch[%d] len = %d, want %d", bi, len(batch), wantLen)
				}
				flat = append(flat, batch...)
			}
			if len(flat) != n {
				t.Fatalf("total rows = %d, want %d", len(flat), n)
			}
			for i, row := range flat {
				if row[0].Kind != Int64 || row[0].Int64 != int64(i) {
					t.Fatalf("row[%d][0] = %+v, want %d", i, row[0], i)
				}
				if want := "row-" + strconv.Itoa(i); row[1].Kind != String || row[1].String != want {
					t.Fatalf("row[%d][1] = %+v, want %q", i, row[1], want)
				}
				if want := []byte{byte(i), byte(i >> 8)}; row[2].Kind != Bytes || !bytes.Equal(row[2].Bytes, want) {
					t.Fatalf("row[%d][2] = %+v, want %x", i, row[2], want)
				}
			}
		})

		t.Run(fmt.Sprintf("zero_cols_rows=%d", n), func(t *testing.T) {
			rec := &recordingStream{retainByCopy: true}
			b := NewRowBatcher(nil, 0, rec)
			for i := range n {
				row := b.NextRow()
				if len(row) != 0 {
					t.Fatalf("row[%d] len = %d, want 0", i, len(row))
				}
				if truncated, err := b.Commit(); err != nil || truncated {
					t.Fatalf("Commit(%d) = (%v, %v)", i, truncated, err)
				}
			}
			if err := b.Flush(); err != nil {
				t.Fatalf("Flush = %v", err)
			}
			if b.arena != nil {
				t.Fatal("expected nil arena for zero-column result")
			}
			if got, want := len(b.batch), wantCap(n); got != want {
				t.Fatalf("len(batch) = %d, want %d", got, want)
			}
			total := 0
			for _, batch := range rec.batches {
				total += len(batch)
			}
			if total != n {
				t.Fatalf("total rows = %d, want %d", total, n)
			}
		})
	}
}

func makeSingleRowColumns(numCols int) []Column {
	cols := make([]Column, numCols)
	for i := range cols {
		cols[i] = Column{Name: "c" + strconv.Itoa(i), TypeName: "INT8"}
	}
	return cols
}

func singleRowStreamSession(cols []Column) *mockStreamSession {
	return &mockStreamSession{
		fn: func(_ context.Context, _ string, opts QueryOptions, stream ResultStream) error {
			if err := stream.OnResultStart(ResultHeader{
				StatementIndex: 0,
				Statement:      "SELECT 1",
				Columns:        cols,
			}); err != nil {
				return err
			}
			b := NewRowBatcher(cols, opts.MaxResultBytes, stream)
			row := b.NextRow()
			for i := range cols {
				row[i] = Value{Kind: Int64, Int64: int64(i)}
			}
			if _, err := b.Commit(); err != nil {
				return err
			}
			if err := b.Flush(); err != nil {
				return err
			}
			return stream.OnResultEnd(ResultEnd{})
		},
	}
}

func TestRowBatcherSingleRowAllocations(t *testing.T) {
	cases := []struct {
		numCols  int
		maxBytes int64
	}{
		{numCols: 5, maxBytes: 12 * 1024},
		{numCols: 20, maxBytes: 40 * 1024},
		{numCols: 100, maxBytes: 180 * 1024},
	}
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(fmt.Sprintf("cols=%d", tc.numCols), func(t *testing.T) {
			cols := makeSingleRowColumns(tc.numCols)
			ss := singleRowStreamSession(cols)
			res := testing.Benchmark(func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					results, err := CollectResults(ctx, ss, "SELECT 1", QueryOptions{})
					if err != nil || len(results) != 1 || len(results[0].Rows) != 1 {
						b.Fatalf("CollectResults = %+v, %v", results, err)
					}
				}
			})
			got := res.AllocedBytesPerOp()
			t.Logf("1-row CollectResults (%d cols): %d B/op, %d allocs/op", tc.numCols, got, res.AllocsPerOp())
			if got >= tc.maxBytes {
				t.Fatalf("AllocedBytesPerOp = %d B, want < %d B", got, tc.maxBytes)
			}
		})
	}
}

func BenchmarkRowBatcherSingleRow(b *testing.B) {
	ctx := context.Background()
	for _, numCols := range []int{5, 20, 100} {
		b.Run(fmt.Sprintf("cols=%d", numCols), func(b *testing.B) {
			cols := makeSingleRowColumns(numCols)
			ss := singleRowStreamSession(cols)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if _, err := CollectResults(ctx, ss, "SELECT 1", QueryOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
