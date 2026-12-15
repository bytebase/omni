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
	"time"

	omnidriver "github.com/bytebase/omni/driver"
)

type recordingStream struct {
	headers            []omnidriver.ResultHeader
	batchSizes         []int
	rowsByStart        [][][]omnidriver.Value
	ends               []omnidriver.ResultEnd
	abortOnStart       int
	abortOnRow         int
	abortErr           error
	startCalls         int
	rowCalls           int
	onResultEndCheck   func()
	activeCursorsOnEnd []int
}

func (r *recordingStream) OnResultStart(h omnidriver.ResultHeader) error {
	r.startCalls++
	r.headers = append(r.headers, h)
	r.rowsByStart = append(r.rowsByStart, nil)
	if r.abortErr != nil && r.startCalls == r.abortOnStart {
		return r.abortErr
	}
	return nil
}

func (r *recordingStream) OnRows(rows [][]omnidriver.Value) error {
	r.rowCalls++
	r.batchSizes = append(r.batchSizes, len(rows))
	idx := len(r.rowsByStart) - 1
	for _, row := range rows {
		r.rowsByStart[idx] = append(r.rowsByStart[idx], slices.Clone(row))
	}
	if r.abortErr != nil && r.rowCalls == r.abortOnRow {
		return r.abortErr
	}
	return nil
}

func (r *recordingStream) OnResultEnd(end omnidriver.ResultEnd) error {
	if r.onResultEndCheck != nil {
		r.onResultEndCheck()
	}
	r.ends = append(r.ends, end)
	return nil
}

type fakeStreamConnector struct {
	mu            sync.Mutex
	queries       []string
	activeCursors int
	ltzRows       int
	defaultZone   string
	rawMode       bool
	tzErr         error
	allNullFirstN int
	lastCloseCtx  error
	onExec        func(conn *fakeStreamConn, query string)
}

func (c *fakeStreamConnector) Connect(context.Context) (sqldriver.Conn, error) {
	c.mu.Lock()
	zone := c.defaultZone
	c.mu.Unlock()
	if zone == "" {
		zone = "+00:00"
	}
	return &fakeStreamConn{parent: c, sessionZone: zone}, nil
}

func (*fakeStreamConnector) Driver() sqldriver.Driver { return nil }

func (c *fakeStreamConnector) activeCursorCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.activeCursors
}

func (c *fakeStreamConnector) lastCloseCtxErr() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastCloseCtx
}

// fakeStreamConn tracks sessionZone per physical connection so tests verify
// SESSIONTIMEZONE is read on s.conn rather than a different pooled connection.
type fakeStreamConn struct {
	parent      *fakeStreamConnector
	sessionZone string
}

func (*fakeStreamConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeStreamConn) Close() error                           { return nil }
func (*fakeStreamConn) Begin() (sqldriver.Tx, error)           { return nil, errors.New("unused") }

func (c *fakeStreamConn) ExecContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Result, error) {
	trimmed := strings.TrimSpace(query)
	c.parent.mu.Lock()
	c.parent.queries = append(c.parent.queries, "EXEC:"+trimmed)
	c.parent.mu.Unlock()

	upper := strings.ToUpper(trimmed)
	if strings.Contains(upper, "ALTER SESSION") && strings.Contains(upper, "TIME_ZONE") {
		if idx := strings.IndexByte(trimmed, '\''); idx >= 0 {
			if end := strings.IndexByte(trimmed[idx+1:], '\''); end >= 0 {
				c.sessionZone = trimmed[idx+1 : idx+1+end]
			}
		}
	}
	if c.parent.onExec != nil {
		c.parent.onExec(c, trimmed)
	}
	return sqldriver.RowsAffected(0), nil
}

func (c *fakeStreamConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	trimmed := strings.TrimSpace(query)
	c.parent.mu.Lock()
	c.parent.queries = append(c.parent.queries, "QUERY:"+trimmed)
	if strings.EqualFold(trimmed, "SELECT SESSIONTIMEZONE FROM DUAL") {
		tzErr := c.parent.tzErr
		c.parent.mu.Unlock()
		if tzErr != nil {
			return nil, tzErr
		}
		return &fakeZoneRows{zone: c.sessionZone}, nil
	}
	c.parent.activeCursors++
	rawMode := c.parent.rawMode
	total := c.parent.ltzRows
	allNullFirstN := c.parent.allNullFirstN
	c.parent.mu.Unlock()

	if rawMode {
		return &fakeRawRows{parent: c.parent, ctx: ctx, total: total}, nil
	}
	return &fakeLTZRows{parent: c.parent, ctx: ctx, total: total, allNullFirstN: allNullFirstN}, nil
}

type fakeZoneRows struct {
	zone string
	done bool
}

func (*fakeZoneRows) Columns() []string                     { return []string{"SESSIONTIMEZONE"} }
func (*fakeZoneRows) Close() error                          { return nil }
func (*fakeZoneRows) ColumnTypeDatabaseTypeName(int) string { return "NCHAR" }
func (r *fakeZoneRows) Next(dest []sqldriver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.zone
	return nil
}

// fakeRawRows reuses one mutable []byte backing buffer across rows to verify
// database/sql cloning into *[]byte and NULL reset.
type fakeRawRows struct {
	parent *fakeStreamConnector
	ctx    context.Context
	total  int
	idx    int
	buf    [8]byte
	closed bool
}

func (*fakeRawRows) Columns() []string { return []string{"ID", "BIN"} }
func (r *fakeRawRows) Close() error {
	r.parent.mu.Lock()
	if !r.closed {
		r.closed = true
		r.parent.activeCursors--
		if r.ctx != nil {
			r.parent.lastCloseCtx = r.ctx.Err()
		}
	}
	r.parent.mu.Unlock()
	return nil
}
func (*fakeRawRows) ColumnTypeDatabaseTypeName(i int) string {
	if i == 0 {
		return "INT"
	}
	return "RAW"
}
func (r *fakeRawRows) Next(dest []sqldriver.Value) error {
	if r.idx >= r.total {
		return io.EOF
	}
	n := r.idx
	r.idx++
	dest[0] = int64(n)
	if n%3 == 1 {
		dest[1] = nil
		return nil
	}
	r.buf[0] = byte(n)
	r.buf[1] = byte(n >> 8)
	dest[1] = r.buf[:2]
	return nil
}

type fakeLTZRows struct {
	parent        *fakeStreamConnector
	ctx           context.Context
	total         int
	idx           int
	allNullFirstN int
	closed        bool
}

func (*fakeLTZRows) Columns() []string { return []string{"ID", "AT"} }
func (r *fakeLTZRows) Close() error {
	r.parent.mu.Lock()
	if !r.closed {
		r.closed = true
		r.parent.activeCursors--
		if r.ctx != nil {
			r.parent.lastCloseCtx = r.ctx.Err()
		}
	}
	r.parent.mu.Unlock()
	return nil
}
func (*fakeLTZRows) ColumnTypeDatabaseTypeName(i int) string {
	if i == 0 {
		return "INT"
	}
	return "TimeStampLTZ_DTY"
}
func (r *fakeLTZRows) Next(dest []sqldriver.Value) error {
	if r.idx >= r.total {
		return io.EOF
	}
	n := r.idx
	r.idx++
	dest[0] = int64(n)
	if n < r.allNullFirstN || n%50 == 49 {
		dest[1] = nil
		return nil
	}
	// Stored instant: 2026-03-04 03:06:07 UTC + n seconds.
	dest[1] = time.Date(2026, 3, 4, 3, 6, 7+n, 0, time.UTC)
	return nil
}

func TestQueryStreamBatchingBytesCloneAndAbort(t *testing.T) {
	ctx := context.Background()
	const totalRows = omnidriver.DefaultStreamBatchRows + 88

	conn := &fakeStreamConnector{rawMode: true, ltzRows: totalRows}
	db := sql.OpenDB(conn)
	defer db.Close()
	sess, err := (&Driver{db: db}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	rec := &recordingStream{}
	rec.onResultEndCheck = func() {
		rec.activeCursorsOnEnd = append(rec.activeCursorsOnEnd, conn.activeCursorCount())
	}
	if err := omnidriver.QueryStream(ctx, sess, "SELECT ID, BIN FROM t", omnidriver.QueryOptions{}, rec); err != nil {
		t.Fatalf("QueryStream: %v", err)
	}
	if !slices.Equal(rec.batchSizes, []int{omnidriver.DefaultStreamBatchRows, 88}) {
		t.Fatalf("batchSizes = %v, want [%d 88]", rec.batchSizes, omnidriver.DefaultStreamBatchRows)
	}
	if len(rec.ends) != 1 || rec.ends[0].Err != nil || rec.ends[0].Truncated {
		t.Fatalf("ends = %+v", rec.ends)
	}
	if !slices.Equal(rec.activeCursorsOnEnd, []int{0}) {
		t.Fatalf("activeCursors inside OnResultEnd = %v, want [0]", rec.activeCursorsOnEnd)
	}
	if conn.lastCloseCtxErr() != nil {
		t.Fatalf("normal close saw cancelled stmtCtx: %v", conn.lastCloseCtxErr())
	}
	rows := rec.rowsByStart[0]
	if len(rows) != totalRows {
		t.Fatalf("rows = %d, want %d", len(rows), totalRows)
	}
	for i, row := range rows {
		if row[0].Kind != omnidriver.Int64 || row[0].Int64 != int64(i) {
			t.Fatalf("row %d id = %+v, want %d", i, row[0], i)
		}
		if i%3 == 1 {
			if row[1].Kind != omnidriver.Null {
				t.Fatalf("row %d bin = %+v, want NULL", i, row[1])
			}
			continue
		}
		wantBytes := []byte{byte(i), byte(i >> 8)}
		if row[1].Kind != omnidriver.Bytes || !bytes.Equal(row[1].Bytes, wantBytes) {
			t.Fatalf("row %d bin = %+v, want %x", i, row[1], wantBytes)
		}
	}

	// CollectResults parity.
	collected, err := sess.Query(ctx, "SELECT ID, BIN FROM t", omnidriver.QueryOptions{})
	if err != nil || len(collected) != 1 || len(collected[0].Rows) != totalRows {
		t.Fatalf("Query parity = %+v, %v", collected, err)
	}

	// Callback abort mid-stream cancels stmtCtx before rows.Close() and stops without calling OnResultEnd.
	sentinel := errors.New("stop after first batch")
	abortRec := &recordingStream{abortOnRow: 1, abortErr: sentinel}
	if err := omnidriver.QueryStream(ctx, sess, "SELECT ID, BIN FROM t", omnidriver.QueryOptions{}, abortRec); !errors.Is(err, sentinel) {
		t.Fatalf("abort err = %v, want %v", err, sentinel)
	}
	if len(abortRec.batchSizes) != 1 || len(abortRec.ends) != 0 {
		t.Fatalf("abort batches=%v ends=%d, want 1 batch and 0 ends", abortRec.batchSizes, len(abortRec.ends))
	}
	if conn.activeCursorCount() != 0 {
		t.Fatalf("activeCursors after abort = %d, want 0", conn.activeCursorCount())
	}
	if !errors.Is(conn.lastCloseCtxErr(), context.Canceled) {
		t.Fatalf("OnRows abort closeCtxErr = %v, want context.Canceled", conn.lastCloseCtxErr())
	}

	// Callback abort on OnResultStart cancels stmtCtx before rows.Close().
	abortStartRec := &recordingStream{abortOnStart: 1, abortErr: sentinel}
	if err := omnidriver.QueryStream(ctx, sess, "SELECT ID, BIN FROM t", omnidriver.QueryOptions{}, abortStartRec); !errors.Is(err, sentinel) {
		t.Fatalf("OnResultStart abort err = %v, want %v", err, sentinel)
	}
	if conn.activeCursorCount() != 0 {
		t.Fatalf("activeCursors after OnResultStart abort = %d, want 0", conn.activeCursorCount())
	}
	if !errors.Is(conn.lastCloseCtxErr(), context.Canceled) {
		t.Fatalf("OnResultStart abort closeCtxErr = %v, want context.Canceled", conn.lastCloseCtxErr())
	}
}

func TestQueryStreamLocalTimeZoneLargeStreaming(t *testing.T) {
	ctx := context.Background()
	const totalRows = omnidriver.DefaultStreamBatchRows + 100

	t.Run("resolves SESSIONTIMEZONE once per multi-batch statement and skips when all NULL", func(t *testing.T) {
		conn := &fakeStreamConnector{ltzRows: totalRows, defaultZone: "+00:00"}
		db := sql.OpenDB(conn)
		db.SetMaxOpenConns(1)
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &recordingStream{}
		rec.onResultEndCheck = func() {
			rec.activeCursorsOnEnd = append(rec.activeCursorsOnEnd, conn.activeCursorCount())
		}
		script := "ALTER SESSION SET TIME_ZONE = '+02:00'; SELECT ID, AT FROM t"
		if err := omnidriver.QueryStream(ctx, sess, script, omnidriver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if len(rec.headers) != 2 || len(rec.ends) != 2 {
			t.Fatalf("headers=%d ends=%d, want 2/2", len(rec.headers), len(rec.ends))
		}
		if !slices.Equal(rec.activeCursorsOnEnd, []int{0, 0}) {
			t.Fatalf("activeCursorsOnEnd = %v, want all 0", rec.activeCursorsOnEnd)
		}
		if !slices.Equal(rec.batchSizes, []int{omnidriver.DefaultStreamBatchRows, 100}) {
			t.Fatalf("batchSizes = %v, want [%d 100]", rec.batchSizes, omnidriver.DefaultStreamBatchRows)
		}
		rows := rec.rowsByStart[1]
		if len(rows) != totalRows {
			t.Fatalf("rows = %d, want %d", len(rows), totalRows)
		}
		for _, idx := range []int{0, 511, 512, totalRows - 1} {
			want := time.Date(2026, 3, 4, 5, 6, 7+idx, 0, time.UTC)
			if rows[idx][1].Kind != omnidriver.Timestamp || !rows[idx][1].Time.Equal(want) {
				t.Errorf("row %d AT = %+v, want %s", idx, rows[idx][1], want.Format(time.DateTime))
			}
		}
		if rows[49][1].Kind != omnidriver.Null {
			t.Errorf("row 49 AT = %+v, want NULL", rows[49][1])
		}
		tzQueries := 0
		for _, q := range conn.queries {
			if strings.Contains(q, "SESSIONTIMEZONE") {
				tzQueries++
			}
		}
		if tzQueries != 1 {
			t.Fatalf("SESSIONTIMEZONE queries = %d, want 1 (%v)", tzQueries, conn.queries)
		}

		// When all TIMESTAMPLTZ_DTY cells are NULL, SESSIONTIMEZONE is not queried.
		nullConn := &fakeStreamConnector{ltzRows: totalRows, defaultZone: "+02:00", allNullFirstN: totalRows}
		nullDB := sql.OpenDB(nullConn)
		nullDB.SetMaxOpenConns(1)
		defer nullDB.Close()
		nullSess, err := (&Driver{db: nullDB}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer nullSess.Close()

		nullRec := &recordingStream{}
		if err := omnidriver.QueryStream(ctx, nullSess, "SELECT ID, AT FROM t", omnidriver.QueryOptions{}, nullRec); err != nil {
			t.Fatalf("all-NULL QueryStream: %v", err)
		}
		if len(nullRec.rowsByStart[0]) != totalRows {
			t.Fatalf("all-NULL rows = %d, want %d", len(nullRec.rowsByStart[0]), totalRows)
		}
		for _, q := range nullConn.queries {
			if strings.Contains(q, "SESSIONTIMEZONE") {
				t.Fatalf("unexpected SESSIONTIMEZONE query for all-NULL result: %v", nullConn.queries)
			}
		}
	})

	t.Run("re-reads SESSIONTIMEZONE on next SELECT after DML trigger changes session zone", func(t *testing.T) {
		conn := &fakeStreamConnector{
			ltzRows:     totalRows,
			defaultZone: "+00:00",
			onExec: func(c *fakeStreamConn, query string) {
				if strings.HasPrefix(strings.ToUpper(query), "INSERT") {
					// Simulate a trigger altering the session time zone during DML.
					c.sessionZone = "+05:00"
				}
			},
		}
		db := sql.OpenDB(conn)
		db.SetMaxOpenConns(1)
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &recordingStream{}
		script := "SELECT ID, AT FROM t; INSERT INTO t VALUES (1); SELECT ID, AT FROM t"
		if err := omnidriver.QueryStream(ctx, sess, script, omnidriver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		if len(rec.headers) != 3 || len(rec.ends) != 3 {
			t.Fatalf("headers=%d ends=%d, want 3/3", len(rec.headers), len(rec.ends))
		}
		// First SELECT renders in +00:00.
		wantFirst := time.Date(2026, 3, 4, 3, 6, 7, 0, time.UTC)
		if !rec.rowsByStart[0][0][1].Time.Equal(wantFirst) {
			t.Fatalf("first SELECT row 0 AT = %+v, want %s", rec.rowsByStart[0][0][1], wantFirst.Format(time.DateTime))
		}
		// Second SELECT queries SESSIONTIMEZONE fresh and renders in +05:00.
		wantSecond := time.Date(2026, 3, 4, 8, 6, 7, 0, time.UTC)
		for _, idx := range []int{0, 511, 512, totalRows - 1} {
			want := wantSecond.Add(time.Duration(idx) * time.Second)
			if !rec.rowsByStart[2][idx][1].Time.Equal(want) {
				t.Errorf("second SELECT row %d AT = %+v, want %s", idx, rec.rowsByStart[2][idx][1], want.Format(time.DateTime))
			}
		}
		tzQueries := 0
		for _, q := range conn.queries {
			if strings.Contains(q, "SESSIONTIMEZONE") {
				tzQueries++
			}
		}
		if tzQueries != 2 {
			t.Fatalf("SESSIONTIMEZONE queries = %d, want 2 (%v)", tzQueries, conn.queries)
		}
	})

	t.Run("all-NULL first 550 rows resolves lazily on first non-NULL LTZ cell", func(t *testing.T) {
		conn := &fakeStreamConnector{ltzRows: totalRows, defaultZone: "+03:00", allNullFirstN: 550}
		db := sql.OpenDB(conn)
		db.SetMaxOpenConns(1)
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &recordingStream{}
		if err := omnidriver.QueryStream(ctx, sess, "SELECT ID, AT FROM t", omnidriver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream: %v", err)
		}
		rows := rec.rowsByStart[0]
		if rows[0][1].Kind != omnidriver.Null || rows[549][1].Kind != omnidriver.Null {
			t.Fatalf("first 550 rows should be NULL")
		}
		want := time.Date(2026, 3, 4, 6, 6, 7+550, 0, time.UTC)
		if rows[550][1].Kind != omnidriver.Timestamp || !rows[550][1].Time.Equal(want) {
			t.Fatalf("row 550 AT = %+v, want %s", rows[550][1], want.Format(time.DateTime))
		}
	})

	t.Run("SESSIONTIMEZONE error is propagated instead of falling back to UTC", func(t *testing.T) {
		conn := &fakeStreamConnector{ltzRows: totalRows, tzErr: errors.New("ORA-03113: end-of-file")}
		db := sql.OpenDB(conn)
		db.SetMaxOpenConns(1)
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		rec := &recordingStream{}
		if err := omnidriver.QueryStream(ctx, sess, "SELECT ID, AT FROM t", omnidriver.QueryOptions{}, rec); err != nil {
			t.Fatalf("QueryStream returned script error: %v", err)
		}
		if len(rec.ends) != 1 || rec.ends[0].Err == nil || !strings.Contains(rec.ends[0].Err.Error(), "ORA-03113") {
			t.Fatalf("ends = %+v, want propagated SESSIONTIMEZONE error", rec.ends)
		}
	})

	t.Run("MaxResultBytes > 0 resolves SESSIONTIMEZONE inline on first non-NULL LTZ cell", func(t *testing.T) {
		conn := &fakeStreamConnector{ltzRows: 10, defaultZone: "+02:00"}
		db := sql.OpenDB(conn)
		db.SetMaxOpenConns(1)
		defer db.Close()
		sess, err := (&Driver{db: db}).Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		results, err := sess.Query(ctx, "SELECT ID, AT FROM t", omnidriver.QueryOptions{MaxResultBytes: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil || !results[0].Truncated || len(results[0].Rows) != 1 {
			t.Fatalf("results = %+v", results)
		}
		want := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
		if !results[0].Rows[0][1].Time.Equal(want) {
			t.Errorf("row 0 AT = %+v, want %s", results[0].Rows[0][1], want.Format(time.DateTime))
		}
	})
}

const oracle1200RowsQuery = `SELECT LEVEL AS id, CAST(TO_TIMESTAMP_TZ('2026-06-15 12:00:00 UTC', 'YYYY-MM-DD HH24:MI:SS TZR') AS TIMESTAMP WITH LOCAL TIME ZONE) AS ltz, UTL_RAW.CAST_TO_RAW('raw-' || LEVEL) AS raw_col FROM DUAL CONNECT BY LEVEL <= 1200`

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	script := "ALTER SESSION SET TIME_ZONE = 'Europe/Berlin';\n" + oracle1200RowsQuery
	rec := &recordingStream{}
	if err := omnidriver.QueryStream(ctx, sess, script, omnidriver.QueryOptions{}, rec); err != nil {
		t.Fatalf("QueryStream: %v", err)
	}
	if len(rec.headers) != 2 || len(rec.ends) != 2 {
		t.Fatalf("headers=%d ends=%d, want 2/2", len(rec.headers), len(rec.ends))
	}
	if rec.ends[0].Err != nil || rec.ends[1].Err != nil || rec.ends[1].Truncated {
		t.Fatalf("ends = %+v", rec.ends)
	}
	if rec.headers[1].Columns[1].TypeName != "TIMESTAMPLTZ_DTY" {
		t.Fatalf("ltz column TypeName = %q, want TIMESTAMPLTZ_DTY", rec.headers[1].Columns[1].TypeName)
	}
	if !slices.Equal(rec.batchSizes, []int{512, 512, 176}) {
		t.Fatalf("batchSizes = %v, want [512 512 176]", rec.batchSizes)
	}
	rows := rec.rowsByStart[1]
	if len(rows) != 1200 {
		t.Fatalf("len(rows) = %d, want 1200", len(rows))
	}
	// 2026-06-15 12:00:00 UTC renders as 14:00:00 in Europe/Berlin (CEST, UTC+2).
	wantLTZ := time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC)
	for i, row := range rows {
		wantID := fmt.Sprintf("%d", i+1)
		if row[0].Kind != omnidriver.String || row[0].String != wantID {
			t.Fatalf("row %d id = %+v, want %q", i, row[0], wantID)
		}
		if row[1].Kind != omnidriver.Timestamp || !row[1].Time.Equal(wantLTZ) {
			t.Fatalf("row %d ltz = %+v, want %s", i, row[1], wantLTZ.Format(time.DateTime))
		}
		wantRaw := []byte(fmt.Sprintf("raw-%d", i+1))
		if row[2].Kind != omnidriver.Bytes || !bytes.Equal(row[2].Bytes, wantRaw) {
			t.Fatalf("row %d raw_col = %+v, want %q", i, row[2], wantRaw)
		}
	}

	collected, err := sess.Query(ctx, oracle1200RowsQuery, omnidriver.QueryOptions{})
	if err != nil || len(collected) != 1 || collected[0].Err != nil {
		t.Fatalf("Query parity = %+v, %v", collected, err)
	}
	if len(collected[0].Rows) != 1200 {
		t.Fatalf("Query len(Rows) = %d, want 1200", len(collected[0].Rows))
	}
	if !collected[0].Rows[0][1].Time.Equal(wantLTZ) || !collected[0].Rows[1199][1].Time.Equal(wantLTZ) {
		t.Fatalf("Query boundary ltz = %+v / %+v", collected[0].Rows[0][1], collected[0].Rows[1199][1])
	}
	if !bytes.Equal(collected[0].Rows[0][2].Bytes, []byte("raw-1")) || !bytes.Equal(collected[0].Rows[1199][2].Bytes, []byte("raw-1200")) {
		t.Fatalf("Query boundary raw = %q / %q", collected[0].Rows[0][2].Bytes, collected[0].Rows[1199][2].Bytes)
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

	sentinel := errors.New("stop oracle stream after first batch")
	rec := &recordingStream{abortOnRow: 1, abortErr: sentinel}
	err = omnidriver.QueryStream(ctx, sess, oracle1200RowsQuery, omnidriver.QueryOptions{}, rec)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if !slices.Equal(rec.batchSizes, []int{512}) || len(rec.ends) != 0 {
		t.Fatalf("abort batches=%v ends=%d, want [512] and 0", rec.batchSizes, len(rec.ends))
	}
}
