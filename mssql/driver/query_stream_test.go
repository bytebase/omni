package driver

import (
	"bytes"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"

	gomssqldb "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/driver"
)

type streamRecorder struct {
	headers          []driver.ResultHeader
	batchSizes       []int
	rowsByStart      [][][]driver.Value
	ends             []driver.ResultEnd
	abortOnStart     int
	abortOnRow       int
	abortOnEnd       int
	abortErr         error
	startCalls       int
	rowCalls         int
	endCalls         int
	totalRowsEmitted int
}

func (r *streamRecorder) OnResultStart(h driver.ResultHeader) error {
	r.startCalls++
	r.headers = append(r.headers, h)
	r.rowsByStart = append(r.rowsByStart, nil)
	if r.abortErr != nil && r.startCalls == r.abortOnStart {
		return r.abortErr
	}
	return nil
}

func (r *streamRecorder) OnRows(rows [][]driver.Value) error {
	r.rowCalls++
	r.batchSizes = append(r.batchSizes, len(rows))
	r.totalRowsEmitted += len(rows)
	idx := len(r.rowsByStart) - 1
	for _, row := range rows {
		r.rowsByStart[idx] = append(r.rowsByStart[idx], slices.Clone(row))
	}
	if r.abortErr != nil && r.rowCalls == r.abortOnRow {
		return r.abortErr
	}
	return nil
}

func (r *streamRecorder) OnResultEnd(end driver.ResultEnd) error {
	r.endCalls++
	r.ends = append(r.ends, end)
	if r.abortErr != nil && r.endCalls == r.abortOnEnd {
		return r.abortErr
	}
	return nil
}

type fakeStreamRowsConnector struct {
	makeRows func(ctx context.Context) sqldriver.Rows
}

func (c *fakeStreamRowsConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeStreamRowsConn{makeRows: c.makeRows}, nil
}
func (*fakeStreamRowsConnector) Driver() sqldriver.Driver { return nil }

type fakeStreamRowsConn struct {
	makeRows func(ctx context.Context) sqldriver.Rows
}

func (*fakeStreamRowsConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeStreamRowsConn) Close() error                           { return nil }
func (*fakeStreamRowsConn) Begin() (sqldriver.Tx, error)           { return nil, errors.New("unused") }
func (c *fakeStreamRowsConn) QueryContext(ctx context.Context, _ string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	return c.makeRows(ctx), nil
}

type fakeMultiSetRows struct {
	ctx            context.Context
	sets           []int
	set            int
	idx            int
	buf            [4]byte
	mu             sync.Mutex
	closed         bool
	ctxErrOnClose  error
	failAtSet      int // -1 means never fail
	failAtRow      int // row index within failAtSet to return failErr
	failErr        error
	failOnNextSet  int // -1 means never fail in NextResultSet
	failNextSetErr error
}

func newFakeMultiSetRows(ctx context.Context, sets []int) *fakeMultiSetRows {
	return &fakeMultiSetRows{
		ctx:           ctx,
		sets:          sets,
		failAtSet:     -1,
		failOnNextSet: -1,
	}
}

func (r *fakeMultiSetRows) Columns() []string { return []string{"id", "bin"} }
func (r *fakeMultiSetRows) Close() error {
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		if r.ctx != nil {
			r.ctxErrOnClose = r.ctx.Err()
		}
	}
	r.mu.Unlock()
	return nil
}

func (r *fakeMultiSetRows) closeCtxErr() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ctxErrOnClose
}

func (*fakeMultiSetRows) ColumnTypeDatabaseTypeName(i int) string {
	if i == 0 {
		return "INT"
	}
	return "VARBINARY"
}

func (r *fakeMultiSetRows) Next(dest []sqldriver.Value) error {
	if r.set == r.failAtSet && r.idx == r.failAtRow {
		return r.failErr
	}
	if r.set >= len(r.sets) || r.idx >= r.sets[r.set] {
		return io.EOF
	}
	n := r.idx
	r.idx++
	dest[0] = int64(n)
	switch n % 3 {
	case 1:
		dest[1] = nil
	case 2:
		dest[1] = []byte{}
	default:
		r.buf[0] = byte(n)
		r.buf[1] = byte(n >> 8)
		dest[1] = r.buf[:2]
	}
	return nil
}

func (r *fakeMultiSetRows) HasNextResultSet() bool {
	return r.set+1 < len(r.sets) || r.set == r.failOnNextSet
}

func (r *fakeMultiSetRows) NextResultSet() error {
	if r.set == r.failOnNextSet {
		err := r.failNextSetErr
		r.failOnNextSet = -1
		return err
	}
	if r.set+1 >= len(r.sets) {
		return io.EOF
	}
	r.set++
	r.idx = 0
	return nil
}

func TestQueryStreamBatchingBytesCloneAndAbort(t *testing.T) {
	ctx := context.Background()
	const totalRows = driver.DefaultStreamBatchRows + 88

	t.Run("single statement streams in batches with non-aliased bytes and null reset", func(t *testing.T) {
		var lastRows *fakeMultiSetRows
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(qctx context.Context) sqldriver.Rows {
				lastRows = newFakeMultiSetRows(qctx, []int{totalRows})
				return lastRows
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, "SELECT id, bin FROM t;", driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if !slices.Equal(rec.batchSizes, []int{driver.DefaultStreamBatchRows, 88}) {
			t.Fatalf("batchSizes = %v, want [%d 88]", rec.batchSizes, driver.DefaultStreamBatchRows)
		}
		if len(rec.ends) != 1 || rec.ends[0].Err != nil {
			t.Fatalf("ends = %+v", rec.ends)
		}
		if lastRows.closeCtxErr() != nil {
			t.Fatalf("normal close saw cancelled stmtCtx: %v", lastRows.closeCtxErr())
		}
		for i, row := range rec.rowsByStart[0] {
			if row[0].Int64 != int64(i) {
				t.Fatalf("row %d id = %+v", i, row[0])
			}
			switch i % 3 {
			case 1:
				if row[1].Kind != driver.Null {
					t.Fatalf("row %d bin = %+v, want NULL", i, row[1])
				}
			case 2:
				if row[1].Kind != driver.Bytes || row[1].Bytes == nil || len(row[1].Bytes) != 0 {
					t.Fatalf("row %d bin = %+v, want non-nil empty bytes", i, row[1])
				}
			default:
				want := []byte{byte(i), byte(i >> 8)}
				if row[1].Kind != driver.Bytes || !bytes.Equal(row[1].Bytes, want) {
					t.Fatalf("row %d bin = %+v, want %x", i, row[1], want)
				}
			}
		}

		// Callback abort on OnRows cancels stmtCtx before rows.Close() and stops without OnResultEnd.
		sentinel := errors.New("abort mssql stream")
		abortRec := &streamRecorder{abortOnRow: 1, abortErr: sentinel}
		if err := driver.QueryStream(ctx, sess, "SELECT id, bin FROM t;", driver.QueryOptions{}, abortRec); !errors.Is(err, sentinel) {
			t.Fatalf("abort err = %v, want %v", err, sentinel)
		}
		if len(abortRec.batchSizes) != 1 || len(abortRec.ends) != 0 {
			t.Fatalf("abort batches=%v ends=%d", abortRec.batchSizes, len(abortRec.ends))
		}
		if !errors.Is(lastRows.closeCtxErr(), context.Canceled) {
			t.Fatalf("OnRows abort closeCtxErr = %v, want context.Canceled", lastRows.closeCtxErr())
		}

		// Callback abort on OnResultStart cancels stmtCtx before rows.Close().
		abortStartRec := &streamRecorder{abortOnStart: 1, abortErr: sentinel}
		if err := driver.QueryStream(ctx, sess, "SELECT id, bin FROM t;", driver.QueryOptions{}, abortStartRec); !errors.Is(err, sentinel) {
			t.Fatalf("OnResultStart abort err = %v, want %v", err, sentinel)
		}
		if !errors.Is(lastRows.closeCtxErr(), context.Canceled) {
			t.Fatalf("OnResultStart abort closeCtxErr = %v, want context.Canceled", lastRows.closeCtxErr())
		}
	})

	t.Run("multi-statement batch buffers, matches, and replays in stream batches", func(t *testing.T) {
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(qctx context.Context) sqldriver.Rows {
				return newFakeMultiSetRows(qctx, []int{totalRows, 10})
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, "SELECT id, bin FROM t1;\nSELECT id, bin FROM t2;", driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if len(rec.headers) != 2 || rec.headers[0].StatementIndex != 0 || rec.headers[1].StatementIndex != 1 {
			t.Fatalf("headers = %+v", rec.headers)
		}
		if !slices.Equal(rec.batchSizes, []int{driver.DefaultStreamBatchRows, 88, 10}) {
			t.Fatalf("batchSizes = %v", rec.batchSizes)
		}
		if len(rec.ends) != 2 || rec.ends[0].Err != nil || rec.ends[1].Err != nil {
			t.Fatalf("ends = %+v", rec.ends)
		}
	})

	t.Run("single procedure emits extra sets with ExtraResultStatement and cancels on OnResultEnd abort", func(t *testing.T) {
		var lastRows *fakeMultiSetRows
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(qctx context.Context) sqldriver.Rows {
				lastRows = newFakeMultiSetRows(qctx, []int{2, 3})
				return lastRows
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, "EXEC dbo.two_sets;", driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if len(rec.headers) != 2 || rec.headers[0].StatementIndex != 0 || rec.headers[1].StatementIndex != driver.ExtraResultStatement {
			t.Fatalf("headers = %+v, want [0, -1]", rec.headers)
		}
		collected, err := sess.Query(ctx, "EXEC dbo.two_sets;", driver.QueryOptions{})
		if err != nil || len(collected) != 2 || len(collected[0].Rows) != 2 || len(collected[1].Rows) != 3 {
			t.Fatalf("Query parity = %+v, %v", collected, err)
		}

		// Aborting on OnResultEnd while another result set remains cancels stmtCtx before rows.Close().
		sentinel := errors.New("abort after first procedure set")
		abortEndRec := &streamRecorder{abortOnEnd: 1, abortErr: sentinel}
		if err := driver.QueryStream(ctx, sess, "EXEC dbo.two_sets;", driver.QueryOptions{}, abortEndRec); !errors.Is(err, sentinel) {
			t.Fatalf("OnResultEnd abort err = %v, want %v", err, sentinel)
		}
		if !errors.Is(lastRows.closeCtxErr(), context.Canceled) {
			t.Fatalf("OnResultEnd abort closeCtxErr = %v, want context.Canceled", lastRows.closeCtxErr())
		}
	})
}

type fakeBatchErrRows struct {
	sets      [][]int64 // nil entry represents a 0-column result set
	set       int
	row       int
	errOnNext error // returned by NextResultSet after last set
}

func (r *fakeBatchErrRows) Columns() []string {
	if r.set >= len(r.sets) || r.sets[r.set] == nil {
		return nil
	}
	return []string{"v"}
}
func (*fakeBatchErrRows) Close() error { return nil }
func (r *fakeBatchErrRows) ColumnTypeDatabaseTypeName(int) string {
	return "INT"
}
func (r *fakeBatchErrRows) Next(dest []sqldriver.Value) error {
	if r.set >= len(r.sets) || r.sets[r.set] == nil || r.row >= len(r.sets[r.set]) {
		return io.EOF
	}
	dest[0] = r.sets[r.set][r.row]
	r.row++
	return nil
}
func (r *fakeBatchErrRows) HasNextResultSet() bool {
	return r.set+1 < len(r.sets) || r.errOnNext != nil
}
func (r *fakeBatchErrRows) NextResultSet() error {
	if r.set+1 < len(r.sets) {
		r.set++
		r.row = 0
		return nil
	}
	if r.errOnNext != nil {
		err := r.errOnNext
		r.errOnNext = nil
		return err
	}
	return io.EOF
}

func TestQueryStreamBatchErrorsMidStreamAndLateProcedureFailure(t *testing.T) {
	ctx := context.Background()
	divZero := gomssqldb.Error{
		Number: 8134, Class: 16, State: 1,
		Message:    "Divide by zero error encountered.",
		ServerName: "srv",
		LineNo:     2,
	}

	t.Run("failing multi-statement batch emits zero partial results and preserves prior GO batch", func(t *testing.T) {
		call := 0
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(context.Context) sqldriver.Rows {
				call++
				if call%2 == 1 {
					return &fakeBatchErrRows{sets: [][]int64{{10}}}
				}
				return &fakeBatchErrRows{
					sets:      [][]int64{{1}},
					errOnNext: divZero,
				}
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		script := "SELECT 10;\nGO\nSELECT 1;\nINSERT INTO t VALUES (1/0);"

		rec := &streamRecorder{}
		err = driver.QueryStream(ctx, sess, script, driver.QueryOptions{}, rec)
		if err == nil || !strings.Contains(err.Error(), "Msg 8134") {
			t.Fatalf("QueryStream err = %v, want Msg 8134", err)
		}
		if len(rec.headers) != 1 || len(rec.ends) != 1 || rec.rowsByStart[0][0][0].Int64 != 10 {
			t.Fatalf("QueryStream emitted partial batch results: headers=%+v ends=%+v", rec.headers, rec.ends)
		}

		results, err := sess.Query(ctx, script, driver.QueryOptions{})
		if err == nil || !strings.Contains(err.Error(), "Msg 8134") {
			t.Fatalf("Query err = %v, want Msg 8134", err)
		}
		if len(results) != 1 || len(results[0].Rows) != 1 || results[0].Rows[0][0].Int64 != 10 {
			t.Fatalf("Query results = %+v, want only prior GO batch", results)
		}
	})

	t.Run("unexpected extra result set in multi-statement batch fails with errBatchMismatch and zero rows", func(t *testing.T) {
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(context.Context) sqldriver.Rows {
				return &fakeBatchErrRows{sets: [][]int64{{1}, {2}}}
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		script := "DBCC USEROPTIONS;\nSELECT 1 AS x;"
		rec := &streamRecorder{}
		err = driver.QueryStream(ctx, sess, script, driver.QueryOptions{MaskingEnabled: true}, rec)
		if !errors.Is(err, errBatchMismatch) {
			t.Fatalf("QueryStream err = %v, want errBatchMismatch", err)
		}
		if len(rec.headers) != 0 || rec.totalRowsEmitted != 0 {
			t.Fatalf("QueryStream leaked headers=%d rows=%d", len(rec.headers), rec.totalRowsEmitted)
		}

		results, err := sess.Query(ctx, script, driver.QueryOptions{MaskingEnabled: true})
		if !errors.Is(err, errBatchMismatch) {
			t.Fatalf("Query err = %v, want errBatchMismatch", err)
		}
		if len(results) != 0 {
			t.Fatalf("Query leaked results = %+v", results)
		}
	})

	t.Run("mid-stream error after >512 rows clears Columns and Rows in Session.Query", func(t *testing.T) {
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(qctx context.Context) sqldriver.Rows {
				r := newFakeMultiSetRows(qctx, []int{driver.DefaultStreamBatchRows + 200})
				r.failAtSet = 0
				r.failAtRow = driver.DefaultStreamBatchRows + 50
				r.failErr = divZero
				return r
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, "SELECT id, bin FROM t;", driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream err = %v, want nil with error in OnResultEnd", err)
		}
		if len(rec.batchSizes) != 1 || rec.batchSizes[0] != driver.DefaultStreamBatchRows {
			t.Fatalf("QueryStream batchSizes = %v, want [%d]", rec.batchSizes, driver.DefaultStreamBatchRows)
		}
		if len(rec.ends) != 1 || rec.ends[0].Err == nil || !strings.Contains(rec.ends[0].Err.Error(), "Msg 8134") {
			t.Fatalf("QueryStream ends = %+v, want Msg 8134", rec.ends)
		}

		results, err := sess.Query(ctx, "SELECT id, bin FROM t;", driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v, want nil", err)
		}
		if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "Msg 8134") {
			t.Fatalf("Query results = %+v, want single failed result with Msg 8134", results)
		}
		if results[0].Columns != nil || results[0].Rows != nil {
			t.Fatalf("Query failed result kept Columns=%+v Rows=%d, want nil/nil", results[0].Columns, len(results[0].Rows))
		}
	})

	t.Run("late procedure failure collapses to single failed result in Session.Query while preserving prior GO batch extras", func(t *testing.T) {
		call := 0
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(qctx context.Context) sqldriver.Rows {
				call++
				if call%2 == 1 {
					return newFakeMultiSetRows(qctx, []int{1, 2})
				}
				r := newFakeMultiSetRows(qctx, []int{1, 1, 1})
				r.failAtSet = 2
				r.failAtRow = 0
				r.failErr = divZero
				return r
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		script := "EXEC dbo.p_ok;\nGO\nEXEC dbo.p_late_fail;"

		// QueryStream streams p_ok (2 sets), then p_late_fail set 0, set 1, and failed set 2.
		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, script, driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream err = %v", err)
		}
		if len(rec.headers) != 5 || len(rec.ends) != 5 {
			t.Fatalf("QueryStream headers=%d ends=%d, want 5/5", len(rec.headers), len(rec.ends))
		}
		if rec.headers[2].StatementIndex != 1 || rec.ends[2].Err != nil {
			t.Fatalf("p_late_fail set 0 = header %+v end %+v", rec.headers[2], rec.ends[2])
		}
		if rec.headers[4].StatementIndex != driver.ExtraResultStatement || rec.ends[4].Err == nil || !strings.Contains(rec.ends[4].Err.Error(), "Msg 8134") {
			t.Fatalf("p_late_fail set 2 = header %+v end %+v, want ExtraResultStatement with Msg 8134", rec.headers[4], rec.ends[4])
		}

		// Session.Query returns [p_ok set 0, p_late_fail failed (no Columns/Rows), p_ok set 1].
		results, err := sess.Query(ctx, script, driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v, want nil", err)
		}
		if len(results) != 3 {
			t.Fatalf("Query len(results) = %d (%+v), want 3", len(results), results)
		}
		if results[0].Err != nil || len(results[0].Rows) != 1 || results[0].Statement != "EXEC dbo.p_ok;" {
			t.Errorf("results[0] = %+v, want p_ok set 0", results[0])
		}
		if results[1].Err == nil || !strings.Contains(results[1].Err.Error(), "Msg 8134") || results[1].Columns != nil || results[1].Rows != nil || results[1].Statement != "EXEC dbo.p_late_fail;" {
			t.Errorf("results[1] = %+v, want single failed result with nil Columns/Rows", results[1])
		}
		if results[2].Err != nil || len(results[2].Rows) != 2 || results[2].Statement != "EXEC dbo.p_ok;" {
			t.Errorf("results[2] = %+v, want p_ok set 1 extra", results[2])
		}
	})

	t.Run("non-procedure runStatementAlone drains trailing 0-column set without duplicate StatementIndex", func(t *testing.T) {
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(context.Context) sqldriver.Rows {
				return &fakeBatchErrRows{
					sets: [][]int64{{42}, nil},
				}
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, "SELECT 42;", driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if len(rec.headers) != 1 || len(rec.ends) != 1 || rec.headers[0].StatementIndex != 0 {
			t.Fatalf("headers=%+v ends=%+v, want single result with StatementIndex 0", rec.headers, rec.ends)
		}
		if len(rec.rowsByStart[0]) != 1 || rec.rowsByStart[0][0][0].Int64 != 42 {
			t.Fatalf("rows = %+v, want [[42]]", rec.rowsByStart[0])
		}
	})

	t.Run("non-procedure statements returning extra result sets emit ExtraResultStatement", func(t *testing.T) {
		call := 0
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(context.Context) sqldriver.Rows {
				call++
				if call%2 == 1 {
					return &fakeBatchErrRows{sets: [][]int64{{1}, {101}}}
				}
				return &fakeBatchErrRows{sets: [][]int64{{2}, {202}}}
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		const script = "SELECT 1;\nGO\nSELECT 2;"

		rec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, script, driver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		wantIndices := []int{0, driver.ExtraResultStatement, 1, driver.ExtraResultStatement}
		gotIndices := make([]int, len(rec.headers))
		for i, h := range rec.headers {
			gotIndices[i] = h.StatementIndex
		}
		if !slices.Equal(gotIndices, wantIndices) {
			t.Fatalf("StatementIndex = %v, want %v", gotIndices, wantIndices)
		}

		results, err := sess.Query(ctx, script, driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query: %v", err)
		}
		if len(results) != 4 {
			t.Fatalf("len(results) = %d, want 4", len(results))
		}
		wantRows := []int64{1, 2, 101, 202}
		wantStmts := []string{"SELECT 1;", "SELECT 2;", "SELECT 1;", "SELECT 2;"}
		for i := range results {
			if results[i].Err != nil || results[i].Statement != wantStmts[i] || len(results[i].Rows) != 1 || results[i].Rows[0][0].Int64 != wantRows[i] {
				t.Errorf("results[%d] = stmt=%q err=%v rows=%+v, want stmt=%q row=%d",
					i, results[i].Statement, results[i].Err, results[i].Rows, wantStmts[i], wantRows[i])
			}
		}
	})

	t.Run("withheld OUTPUT rows report Truncated=false under MaxResultBytes for both lone and batch statements", func(t *testing.T) {
		db := sql.OpenDB(&fakeStreamRowsConnector{
			makeRows: func(context.Context) sqldriver.Rows {
				return &fakeBatchErrRows{sets: [][]int64{{1, 2, 3}}}
			},
		})
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		opts := driver.QueryOptions{MaskingEnabled: true, MaxResultBytes: 1}

		// Lone OUTPUT statement.
		const loneScript = "INSERT INTO t OUTPUT inserted.id VALUES (1);"
		loneRec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, loneScript, opts, loneRec); err != nil {
			t.Fatalf("lone QueryStream: %v", err)
		}
		if len(loneRec.headers) != 1 || len(loneRec.ends) != 1 {
			t.Fatalf("lone headers=%d ends=%d, want 1/1", len(loneRec.headers), len(loneRec.ends))
		}
		if loneRec.headers[0].Columns == nil || len(loneRec.rowsByStart[0]) != 0 || loneRec.ends[0].Truncated || !errors.Is(loneRec.ends[0].Err, errWithheldRows) {
			t.Fatalf("lone stream = cols:%+v rows:%d truncated:%v err:%v",
				loneRec.headers[0].Columns, len(loneRec.rowsByStart[0]), loneRec.ends[0].Truncated, loneRec.ends[0].Err)
		}
		loneResults, err := sess.Query(ctx, loneScript, opts)
		if err != nil || len(loneResults) != 1 {
			t.Fatalf("lone Query = %+v, %v", loneResults, err)
		}
		if loneResults[0].Columns == nil || loneResults[0].Rows != nil || loneResults[0].Truncated || !errors.Is(loneResults[0].Err, errWithheldRows) {
			t.Fatalf("lone Query[0] = cols:%+v rows:%+v truncated:%v err:%v",
				loneResults[0].Columns, loneResults[0].Rows, loneResults[0].Truncated, loneResults[0].Err)
		}

		// Multi-statement batch containing an OUTPUT statement.
		const batchScript = "SET NOCOUNT ON;\nINSERT INTO t OUTPUT inserted.id VALUES (1);"
		batchRec := &streamRecorder{}
		if err := driver.QueryStream(ctx, sess, batchScript, opts, batchRec); err != nil {
			t.Fatalf("batch QueryStream: %v", err)
		}
		if len(batchRec.headers) != 2 || len(batchRec.ends) != 2 {
			t.Fatalf("batch headers=%d ends=%d, want 2/2", len(batchRec.headers), len(batchRec.ends))
		}
		if batchRec.headers[1].Columns == nil || len(batchRec.rowsByStart[1]) != 0 || batchRec.ends[1].Truncated || !errors.Is(batchRec.ends[1].Err, errWithheldRows) {
			t.Fatalf("batch stream[1] = cols:%+v rows:%d truncated:%v err:%v",
				batchRec.headers[1].Columns, len(batchRec.rowsByStart[1]), batchRec.ends[1].Truncated, batchRec.ends[1].Err)
		}
		batchResults, err := sess.Query(ctx, batchScript, opts)
		if err != nil || len(batchResults) != 2 {
			t.Fatalf("batch Query = %+v, %v", batchResults, err)
		}
		if batchResults[1].Columns == nil || batchResults[1].Rows != nil || batchResults[1].Truncated || !errors.Is(batchResults[1].Err, errWithheldRows) {
			t.Fatalf("batch Query[1] = cols:%+v rows:%+v truncated:%v err:%v",
				batchResults[1].Columns, batchResults[1].Rows, batchResults[1].Truncated, batchResults[1].Err)
		}
	})
}

const mssql1200RowsQuery = `WITH d(n) AS (
	SELECT v FROM (VALUES (0),(1),(2),(3),(4),(5),(6),(7),(8),(9)) AS t(v)
),
nums(x) AS (
	SELECT TOP (1200) ROW_NUMBER() OVER (ORDER BY (SELECT NULL))
	FROM d a CROSS JOIN d b CROSS JOIN d c CROSS JOIN d e
)
SELECT
	CAST(x AS INT) AS id,
	CONCAT(N'row-', x) AS label,
	CAST(CONCAT('bin-', x) AS VARBINARY(32)) AS payload
FROM nums
ORDER BY x;`

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	rec := &streamRecorder{}
	if err := driver.QueryStream(ctx, sess, mssql1200RowsQuery, driver.QueryOptions{}, rec); err != nil {
		t.Fatalf("QueryStream: %v", err)
	}
	if !slices.Equal(rec.batchSizes, []int{512, 512, 176}) {
		t.Fatalf("batchSizes = %v, want [512 512 176]", rec.batchSizes)
	}
	if len(rec.headers) != 1 || len(rec.ends) != 1 || rec.ends[0].Err != nil || rec.ends[0].Truncated {
		t.Fatalf("headers=%+v ends=%+v", rec.headers, rec.ends)
	}
	rows := rec.rowsByStart[0]
	if len(rows) != 1200 {
		t.Fatalf("len(rows) = %d, want 1200", len(rows))
	}
	for i, row := range rows {
		wantID := int64(i + 1)
		if row[0].Kind != driver.Int64 || row[0].Int64 != wantID {
			t.Fatalf("row %d id = %+v, want %d", i, row[0], wantID)
		}
		wantLabel := fmt.Sprintf("row-%d", wantID)
		if row[1].Kind != driver.String || row[1].String != wantLabel {
			t.Fatalf("row %d label = %+v, want %q", i, row[1], wantLabel)
		}
		wantBin := []byte(fmt.Sprintf("bin-%d", wantID))
		if row[2].Kind != driver.Bytes || !bytes.Equal(row[2].Bytes, wantBin) {
			t.Fatalf("row %d payload = %+v, want %q", i, row[2], wantBin)
		}
	}

	collected, err := sess.Query(ctx, mssql1200RowsQuery, driver.QueryOptions{})
	if err != nil || len(collected) != 1 || collected[0].Err != nil {
		t.Fatalf("Query parity = %+v, %v", collected, err)
	}
	if len(collected[0].Rows) != 1200 {
		t.Fatalf("Query len(Rows) = %d, want 1200", len(collected[0].Rows))
	}
	if !bytes.Equal(collected[0].Rows[0][2].Bytes, []byte("bin-1")) || !bytes.Equal(collected[0].Rows[1199][2].Bytes, []byte("bin-1200")) {
		t.Fatalf("Query boundary payloads = %q / %q", collected[0].Rows[0][2].Bytes, collected[0].Rows[1199][2].Bytes)
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	sentinel := errors.New("stop after first batch")
	rec := &streamRecorder{abortOnRow: 1, abortErr: sentinel}
	err = driver.QueryStream(ctx, sess, mssql1200RowsQuery, driver.QueryOptions{}, rec)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if !slices.Equal(rec.batchSizes, []int{512}) || len(rec.ends) != 0 {
		t.Fatalf("abort batches=%v ends=%d, want [512] and 0", rec.batchSizes, len(rec.ends))
	}
}

func TestQueryBatchDBCCMaskingMismatch(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	const script = "DBCC USEROPTIONS;\nSELECT 1 AS x;"

	rec := &streamRecorder{}
	err = driver.QueryStream(ctx, sess, script, driver.QueryOptions{MaskingEnabled: true}, rec)
	if !errors.Is(err, errBatchMismatch) {
		t.Fatalf("QueryStream err = %v, want errBatchMismatch", err)
	}
	if len(rec.headers) != 0 || rec.totalRowsEmitted != 0 {
		t.Fatalf("QueryStream delivered headers=%d rows=%d, want 0/0", len(rec.headers), rec.totalRowsEmitted)
	}

	results, err := sess.Query(ctx, script, driver.QueryOptions{MaskingEnabled: true})
	if !errors.Is(err, errBatchMismatch) {
		t.Fatalf("Query err = %v, want errBatchMismatch", err)
	}
	if len(results) != 0 {
		t.Fatalf("Query delivered results = %+v, want 0", results)
	}
}

// enginetest/tape drains all rows and result sets inside QueryContext while
// recording, so offline tape replay surfaces these mid-stream and second-set
// SQL Server errors from QueryContext. Mid-row and late-procedure clearing in
// mssqlQueryCollector is pinned by TestQueryStreamBatchErrorsMidStreamAndLateProcedureFailure.
func TestQueryErrorClearsPartialColumnsAndRows(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	execCorpus(t, d.db, `
CREATE PROCEDURE dbo.q_late_fail AS
BEGIN
	SELECT 1 AS a;
	SELECT 1 / 0 AS b;
END;
`)

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	t.Run("immediate divide by zero", func(t *testing.T) {
		results, err := sess.Query(ctx, "SELECT 1/0 AS v;", driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v, want nil", err)
		}
		if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "Msg 8134") {
			t.Fatalf("results = %+v, want single failed result with Msg 8134", results)
		}
		if results[0].Columns != nil || results[0].Rows != nil {
			t.Fatalf("failed result kept Columns=%+v Rows=%d, want nil/nil", results[0].Columns, len(results[0].Rows))
		}
	})

	t.Run("divide by zero after 512 rows", func(t *testing.T) {
		const query = `WITH d(n) AS (
	SELECT v FROM (VALUES (0),(1),(2),(3),(4),(5),(6),(7),(8),(9)) AS t(v)
),
nums(x) AS (
	SELECT TOP (1200) ROW_NUMBER() OVER (ORDER BY (SELECT NULL))
	FROM d a CROSS JOIN d b CROSS JOIN d c CROSS JOIN d e
)
SELECT 1 / CASE WHEN x = 600 THEN 0 ELSE 1 END AS v
FROM nums
ORDER BY x;`
		results, err := sess.Query(ctx, query, driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v, want nil", err)
		}
		if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "Msg 8134") {
			t.Fatalf("results = %+v, want single failed result with Msg 8134", results)
		}
		if results[0].Columns != nil || results[0].Rows != nil {
			t.Fatalf("failed result kept Columns=%+v Rows=%d, want nil/nil", results[0].Columns, len(results[0].Rows))
		}
	})

	t.Run("procedure failing on second result set", func(t *testing.T) {
		results, err := sess.Query(ctx, "EXEC dbo.q_late_fail;", driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v, want nil", err)
		}
		if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "Msg 8134") {
			t.Fatalf("results = %+v, want single failed result with Msg 8134", results)
		}
		if results[0].Columns != nil || results[0].Rows != nil {
			t.Fatalf("failed procedure result kept Columns=%+v Rows=%d, want nil/nil", results[0].Columns, len(results[0].Rows))
		}
	})
}
