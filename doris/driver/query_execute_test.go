package driver

import (
	"bytes"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/doris/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

type stepLogger struct {
	steps []string
}

func (l *stepLogger) CommandExecute(cmd driver.Command) {
	l.steps = append(l.steps, fmt.Sprintf("exec[%d:%d]", cmd.ByteStart, cmd.ByteEnd))
}

func (l *stepLogger) CommandResponse(affected int64, perResult []int64, err error) {
	if err != nil {
		l.steps = append(l.steps, "resp:err")
		return
	}
	l.steps = append(l.steps, fmt.Sprintf("resp:%d:%v", affected, perResult))
}

func (l *stepLogger) TransactionControl(op driver.TransactionOp, err error) {
	if err != nil {
		l.steps = append(l.steps, fmt.Sprintf("tx:%s:err", op))
		return
	}
	l.steps = append(l.steps, fmt.Sprintf("tx:%s", op))
}

func (l *stepLogger) Retry(_ error, attempt, max int) {
	l.steps = append(l.steps, fmt.Sprintf("retry:%d/%d", attempt, max))
}

func TestQueryExecuteAndStats(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_test")

	// 1. Execute: transactional commit, rollback on a failing statement, and
	// auto-commit keeping what ran before the failure.
	txLog := &stepLogger{}
	const setupScript = "CREATE TABLE items (id BIGINT NOT NULL, note VARCHAR(64) NULL) ENGINE=OLAP UNIQUE KEY(id) DISTRIBUTED BY HASH(id) BUCKETS 1 PROPERTIES(\"replication_num\" = \"1\");\nINSERT INTO items VALUES (1, 'a'), (2, 'b'), (3, 'c');\nUPDATE items SET note = 'z' WHERE id <= 2;"
	aff, err := d.Execute(ctx, setupScript, driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Isolation:   driver.RepeatableRead,
		Log:         txLog,
	})
	if err != nil {
		t.Fatalf("Execute tx = (%d, %v)", aff, err)
	}
	if aff != 5 {
		t.Fatalf("Execute tx affected %d rows, want 5", aff)
	}
	if txLog.steps[0] != "tx:BEGIN" || txLog.steps[len(txLog.steps)-1] != "tx:COMMIT" {
		t.Fatalf("tx steps = %v, want a BEGIN first and a COMMIT last", txLog.steps)
	}
	if got := strings.Count(strings.Join(txLog.steps, "|"), "exec["); got != 3 {
		t.Fatalf("tx steps = %v, want 3 commands", txLog.steps)
	}
	rbLog := &stepLogger{}
	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (10, 'rb');\nINSERT INTO missing_items VALUES (11, 'rb');", driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         rbLog,
	}); err == nil {
		t.Fatal("expected duplicate key error")
	}
	if !slices.Contains(rbLog.steps, "tx:ROLLBACK") {
		t.Fatalf("missing rollback: %v", rbLog.steps)
	}

	acLog := &stepLogger{}
	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (20, 'kept');\nINSERT INTO missing_items VALUES (21, 'lost');", driver.ExecuteOptions{
		Transaction: driver.AutoCommit,
		Log:         acLog,
	}); err == nil {
		t.Fatal("expected missing table error")
	}

	// 2. Session.Query: scalar, temporal and binary types, limit rewrite,
	// EXPLAIN, truncation, MySQLError wrapping, DML routed to Exec, and a
	// script stopping at its first failing statement.
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	countRows := func(query string) int64 {
		t.Helper()
		res, err := sess.Query(ctx, query, driver.QueryOptions{})
		if err != nil || len(res) != 1 || res[0].Err != nil || len(res[0].Rows) == 0 {
			t.Fatalf("%s = %+v, %v", query, res, err)
		}
		return res[0].Rows[0][0].Int64
	}
	// Doris accepts no DDL inside a transaction and commits each data change, so
	// the failed transactional script leaves its row: 3 committed + 1 from it + 1
	// from the failed auto-commit script.
	if got := countRows("SELECT COUNT(*) FROM items;"); got != 5 {
		t.Fatalf("items after the three scripts = %d rows, want 5", got)
	}

	res, err := sess.Query(ctx, `SELECT
		42 AS i,
		3.5 AS f,
		'hello' AS s,
		CAST('2026-03-04 05:06:07.123456' AS DATETIME(6)) AS dt,
		CAST('' AS VARCHAR) AS empty_s,
		NULL AS nul;`, driver.QueryOptions{})
	if err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("types query = %+v, %v", res, err)
	}
	row := res[0].Rows[0]
	if row[0].Int64 != 42 || row[2].String != "hello" || row[3].Kind != driver.Timestamp || row[5].Kind != driver.Null {
		t.Fatalf("decoded row = %+v", row)
	}
	if !bytes.Equal([]byte(row[3].Time.Format("2006-01-02 15:04:05.000000")), []byte("2026-03-04 05:06:07.123456")) {
		t.Fatalf("decoded timestamp = %v", row[3].Time)
	}

	limRes, err := sess.Query(ctx, "SELECT id FROM items WHERE id > 0 ORDER BY id;", driver.QueryOptions{Limit: 2})
	if err != nil || len(limRes[0].Rows) != 2 {
		t.Fatalf("limit query = %+v, %v", limRes, err)
	}
	if got := limRes[0].Statement; got != "SELECT id FROM items WHERE id > 0 ORDER BY id LIMIT 2;" {
		t.Fatalf("limit statement = %q", got)
	}

	plan, err := sess.Query(ctx, "SELECT note FROM items WHERE id > 1;", driver.QueryOptions{Explain: true})
	if err != nil || len(plan) != 1 || plan[0].Err != nil || len(plan[0].Rows) == 0 {
		t.Fatalf("explain = %+v, %v", plan, err)
	}
	if got := plan[0].Statement; got != "EXPLAIN SELECT note FROM items WHERE id > 1;" {
		t.Fatalf("explain statement = %q", got)
	}
	if plan[0].Plan == nil || plan[0].Plan.Format != "TEXT" || plan[0].Plan.Executed {
		t.Fatalf("plan metadata = %+v, want a TEXT plan that did not run the statement", plan[0].Plan)
	}

	// DML returns an affected-row count rather than rows.
	dmlRes, err := sess.Query(ctx, "UPDATE items SET note = 'x' WHERE id = 1;", driver.QueryOptions{})
	if err != nil || len(dmlRes) != 1 || dmlRes[0].AffectedRows == nil || len(dmlRes[0].Rows) != 0 {
		t.Fatalf("DML result = %+v, %v", dmlRes, err)
	}

	// A rewrite that fails runs no statement at all: the plan of the first
	// statement is not reported, and no request reaches the server.
	if _, err := sess.Query(ctx, "SELECT 1;\nSELECT FROM WHERE;", driver.QueryOptions{Explain: true}); err == nil {
		t.Fatal("expected an explain rewrite error")
	}

	// A runtime error wraps *mysql.MySQLError and stops the script.
	errRes, err := sess.Query(ctx, "SELECT 1;\nSELECT * FROM missing_tbl;\nSELECT 2;", driver.QueryOptions{})
	if err != nil || len(errRes) != 2 {
		t.Fatalf("runtime error script = %+v, %v", errRes, err)
	}
	// Doris reports a missing table as its generic internal error, not MySQL's 1146.
	var myErr *gomysql.MySQLError
	if !errors.As(errRes[1].Err, &myErr) || myErr.Number != 1105 {
		t.Fatalf("errRes[1].Err = %v, want MySQLError 1105", errRes[1].Err)
	}

	// MaxResultBytes truncates and continues to the next statement.
	truncRes, err := sess.Query(ctx, "SELECT id, repeat('x', 80) FROM items ORDER BY id;\nSELECT 7;", driver.QueryOptions{MaxResultBytes: 200})
	if err != nil || len(truncRes) != 2 || !truncRes[0].Truncated || truncRes[1].Rows[0][0].Int64 != 7 {
		t.Fatalf("truncRes = %+v, %v", truncRes, err)
	}
}

func TestQueryKeepsBackslashEscapes(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_escapes")
	execCorpus(t, d.db, "CREATE TABLE people (id INT, ssn VARCHAR(16)) DUPLICATE KEY(id) DISTRIBUTED BY HASH(id) BUCKETS 1 PROPERTIES (\"replication_num\" = \"1\");\n\nINSERT INTO people VALUES (1, '123-45-6789');")

	var globalMode string
	if err := d.db.QueryRowContext(ctx, "SELECT @@GLOBAL.sql_mode").Scan(&globalMode); err != nil {
		t.Fatal(err)
	}
	if _, err := d.db.ExecContext(ctx, "SET GLOBAL sql_mode = 'NO_BACKSLASH_ESCAPES,PIPES_AS_CONCAT'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := d.db.ExecContext(context.Background(), "SET GLOBAL sql_mode = '"+globalMode+"'"); err != nil {
			t.Errorf("restore the global sql_mode: %v", err)
		}
	})
	// A connection opened after the SET GLOBAL takes the new mode.
	db := testcontainer.OpenWith(t, testcontainer.Options{Database: "omni_qe_escapes"})
	t.Cleanup(func() { _ = db.Close() })
	sess, err := (&Driver{db: db, databaseName: "omni_qe_escapes"}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	sessionMode := func() string {
		t.Helper()
		res, err := sess.Query(ctx, "SELECT @@sql_mode;", driver.QueryOptions{})
		if err != nil || len(res) != 1 || res[0].Err != nil {
			t.Fatalf("sql_mode = %+v, %v", res, err)
		}
		return res[0].Rows[0][0].String
	}
	if got := sessionMode(); got != "PIPES_AS_CONCAT" {
		t.Fatalf("session sql_mode = %q, want the global mode without NO_BACKSLASH_ESCAPES", got)
	}
	// With the backslash an escape, the whole select list up to the comment is one
	// string, as the query span reads it, and ssn is not returned.
	res, err := sess.Query(ctx, "SELECT 'x\\', ssn, ' -- '\n AS y FROM people;", driver.QueryOptions{})
	if err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("escaped query = %+v, %v", res, err)
	}
	if len(res[0].Columns) != 1 || res[0].Rows[0][0].String != "x', ssn, " {
		t.Fatalf("escaped query returned %+v %+v, want the one string column", res[0].Columns, res[0].Rows)
	}

	res, err = sess.Query(ctx, "SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';\nSELECT 1;", driver.QueryOptions{})
	if err != nil || len(res) != 1 || !errors.Is(res[0].Err, errNoBackslashEscapes) {
		t.Fatalf("SET NO_BACKSLASH_ESCAPES = %+v, %v; want its error and the script stopped", res, err)
	}
	if got := sessionMode(); got != "ONLY_FULL_GROUP_BY" {
		t.Fatalf("session sql_mode after SET = %q, want it without NO_BACKSLASH_ESCAPES", got)
	}
}

type captureStream struct {
	startCalls int
	rowsCalls  int
	endCalls   int
	batchSizes []int
	rows       [][]driver.Value
	ends       []driver.ResultEnd
	startErr   error
	rowsErrAt  int
	rowsErr    error
}

func (s *captureStream) OnResultStart(driver.ResultHeader) error {
	s.startCalls++
	return s.startErr
}

func (s *captureStream) OnRows(rows [][]driver.Value) error {
	s.rowsCalls++
	s.batchSizes = append(s.batchSizes, len(rows))
	for _, row := range rows {
		s.rows = append(s.rows, slices.Clone(row))
	}
	if s.rowsErr != nil && s.rowsCalls == s.rowsErrAt {
		return s.rowsErr
	}
	return nil
}

func (s *captureStream) OnResultEnd(end driver.ResultEnd) error {
	s.endCalls++
	s.ends = append(s.ends, end)
	return nil
}

const dorisSeries1200SQL = `WITH d AS (
  SELECT 0 AS n UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
  UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9
),
h AS (
  SELECT 0 AS n UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
  UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9
  UNION ALL SELECT 10 UNION ALL SELECT 11
),
nums AS (
  SELECT CAST((h.n * 100 + b.n * 10 + c.n) + 1 AS BIGINT) AS id
  FROM h CROSS JOIN d b CROSS JOIN d c
)
SELECT id, CONCAT('val-', CAST(id AS VARCHAR)) AS label, HEX(CONCAT('val-', CAST(id AS VARCHAR))) AS hex_label
FROM nums
ORDER BY id;`

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db}

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	stream := &captureStream{}
	if err := driver.QueryStream(ctx, sess, dorisSeries1200SQL, driver.QueryOptions{}, stream); err != nil {
		t.Fatalf("QueryStream = %v", err)
	}
	if stream.startCalls != 1 || stream.endCalls != 1 || stream.ends[0].Err != nil || stream.ends[0].Truncated {
		t.Fatalf("stream lifecycle: start=%d end=%d ends=%+v", stream.startCalls, stream.endCalls, stream.ends)
	}
	wantBatches := []int{driver.DefaultStreamBatchRows, driver.DefaultStreamBatchRows, 1200 - 2*driver.DefaultStreamBatchRows}
	if !slices.Equal(stream.batchSizes, wantBatches) {
		t.Fatalf("batch sizes = %v, want %v", stream.batchSizes, wantBatches)
	}
	if len(stream.rows) != 1200 {
		t.Fatalf("total rows = %d, want 1200", len(stream.rows))
	}
	for i, row := range stream.rows {
		id := i + 1
		if row[0].Kind != driver.Int64 || row[0].Int64 != int64(id) {
			t.Fatalf("row[%d][0] = %+v, want %d", i, row[0], id)
		}
		wantLabel := fmt.Sprintf("val-%d", id)
		if row[1].Kind != driver.String || row[1].String != wantLabel {
			t.Fatalf("row[%d][1] = %+v, want %q", i, row[1], wantLabel)
		}
		wantHex := strings.ToUpper(hex.EncodeToString([]byte(wantLabel)))
		if row[2].Kind != driver.String || row[2].String != wantHex {
			t.Fatalf("row[%d][2] = %+v, want %q", i, row[2], wantHex)
		}
	}

	results, err := sess.Query(ctx, dorisSeries1200SQL, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		t.Fatalf("Session.Query = %+v, %v", results, err)
	}
	if !reflect.DeepEqual(results[0].Rows, stream.rows) {
		t.Fatalf("Session.Query rows differ from QueryStream rows (query=%d, stream=%d)", len(results[0].Rows), len(stream.rows))
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	db := testcontainer.Open(t)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db}

	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	sentinel := errors.New("stop after batch 1")
	stream := &captureStream{rowsErrAt: 1, rowsErr: sentinel}
	err = driver.QueryStream(ctx, sess, dorisSeries1200SQL, driver.QueryOptions{}, stream)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 0 {
		t.Fatalf("callbacks = start:%d rows:%d end:%d, want 1/1/0", stream.startCalls, stream.rowsCalls, stream.endCalls)
	}
	if !slices.Equal(stream.batchSizes, []int{driver.DefaultStreamBatchRows}) {
		t.Fatalf("batchSizes = %v, want [%d]", stream.batchSizes, driver.DefaultStreamBatchRows)
	}

	after, err := sess.Query(ctx, "SELECT 1;", driver.QueryOptions{})
	if err != nil || len(after) != 1 || after[0].Err != nil {
		t.Fatalf("query after callback abort = %+v, %v", after, err)
	}
	if len(after[0].Rows) != 1 || after[0].Rows[0][0].Int64 != 1 {
		t.Fatalf("query after callback abort rows = %+v, want [[1]]", after[0].Rows)
	}
}

type fakeAbortConnector struct {
	rowCount         int
	killErr          error
	sqlModeAfterInit string
	recordSQLMode    bool
	mu               sync.Mutex
	sqlModeCalls     int
	events           []string
	lastRows         *fakeAbortRows
}

func (c *fakeAbortConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeAbortConn{c: c}, nil
}

func (*fakeAbortConnector) Driver() sqldriver.Driver { return nil }

type fakeAbortConn struct {
	c *fakeAbortConnector
}

func (*fakeAbortConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeAbortConn) Close() error                           { return nil }
func (*fakeAbortConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (f *fakeAbortConn) ExecContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Result, error) {
	if strings.HasPrefix(query, "KILL QUERY ") {
		f.c.mu.Lock()
		f.c.events = append(f.c.events, "kill:"+query)
		killErr := f.c.killErr
		f.c.mu.Unlock()
		if killErr != nil {
			return nil, killErr
		}
	} else if strings.HasPrefix(query, "SET SESSION sql_mode") {
		f.c.mu.Lock()
		if f.c.recordSQLMode {
			f.c.events = append(f.c.events, "set_sql_mode:"+query)
		}
		f.c.mu.Unlock()
	}
	return sqldriver.RowsAffected(0), nil
}

func (f *fakeAbortConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if strings.Contains(query, "SELECT CONNECTION_ID()") {
		return &fakeSimpleRows{
			cols: []string{"CONNECTION_ID()"},
			rows: [][]sqldriver.Value{{"42"}},
		}, nil
	}
	if strings.Contains(query, "@@SESSION.sql_mode") {
		f.c.mu.Lock()
		f.c.sqlModeCalls++
		callNum := f.c.sqlModeCalls
		mode := "ONLY_FULL_GROUP_BY"
		if callNum > 1 && f.c.sqlModeAfterInit != "" {
			mode = f.c.sqlModeAfterInit
		}
		if callNum > 1 && f.c.recordSQLMode {
			f.c.events = append(f.c.events, "sql_mode")
		}
		f.c.mu.Unlock()
		return &fakeSimpleRows{
			cols: []string{"@@SESSION.sql_mode"},
			rows: [][]sqldriver.Value{{mode}},
		}, nil
	}
	r := &fakeAbortRows{c: f.c, ctx: ctx, total: f.c.rowCount}
	f.c.mu.Lock()
	f.c.lastRows = r
	f.c.mu.Unlock()
	return r, nil
}

type fakeSimpleRows struct {
	cols []string
	rows [][]sqldriver.Value
	idx  int
}

func (r *fakeSimpleRows) Columns() []string { return r.cols }
func (*fakeSimpleRows) Close() error        { return nil }
func (r *fakeSimpleRows) Next(dest []sqldriver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

type fakeAbortRows struct {
	c           *fakeAbortConnector
	ctx         context.Context
	total       int
	idx         int
	mu          sync.Mutex
	closed      bool
	closeCtxErr error
}

func (*fakeAbortRows) Columns() []string { return []string{"id", "note"} }

func (*fakeAbortRows) ColumnTypeDatabaseTypeName(index int) string {
	if index == 0 {
		return "BIGINT"
	}
	return "VARCHAR"
}

func (r *fakeAbortRows) Next(dest []sqldriver.Value) error {
	if r.idx >= r.total {
		return io.EOF
	}
	r.idx++
	dest[0] = int64(r.idx)
	dest[1] = "payload-value-" + strconv.Itoa(r.idx)
	return nil
}

func (r *fakeAbortRows) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed {
		r.closed = true
		r.closeCtxErr = r.ctx.Err()
		r.c.mu.Lock()
		r.c.events = append(r.c.events, "close")
		r.c.mu.Unlock()
	}
	return nil
}

func TestQueryStreamAbortBeforeClose(t *testing.T) {
	sentinel := errors.New("abort consumer")
	// Unparseable statement sets read=false and returnsData=true so
	// keepBackslashEscapes runs on completion or callback abort.
	const unparseableStmt = "UNPARSEABLE STREAM STATEMENT;"
	cases := []struct {
		name             string
		script           string
		killOnCancel     bool
		killErr          error
		sqlModeAfterInit string
		recordSQLMode    bool
		opts             driver.QueryOptions
		stream           func() *captureStream
		wantErr          error
		wantCtxCancel    bool
		wantEvents       []string
		wantTruncated    bool
	}{
		{
			name:          "OpenDB OnResultStart error cancels stmtCtx before Close",
			script:        "SELECT 1;",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
		},
		{
			name:          "OpenDB OnRows error cancels stmtCtx before Close",
			script:        "SELECT 1;",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
		},
		{
			name:          "killOnCancel OnResultStart error sends KILL QUERY before Close without cancelling stmtCtx",
			script:        "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 42", "close"},
		},
		{
			name:          "killOnCancel OnRows error sends KILL QUERY before Close without cancelling stmtCtx",
			script:        "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 42", "close"},
		},
		{
			name:          "killOnCancel falls back to cancelling stmtCtx when KILL QUERY fails",
			script:        "SELECT 1;",
			killOnCancel:  true,
			killErr:       errors.New("kill denied"),
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"kill:KILL QUERY 42", "close"},
		},
		{
			name:          "normal completion closes without KILL QUERY or cancel",
			script:        "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
		},
		{
			name:          "MaxResultBytes truncation closes without KILL QUERY or cancel",
			script:        "SELECT 1;",
			killOnCancel:  true,
			opts:          driver.QueryOptions{MaxResultBytes: 120},
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
			wantTruncated: true,
		},
		{
			name:             "non-read statement still runs keepBackslashEscapes on OnRows abort",
			script:           unparseableStmt,
			killOnCancel:     true,
			sqlModeAfterInit: "NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY",
			recordSQLMode:    true,
			stream:           func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:          sentinel,
			wantCtxCancel:    false,
			wantEvents: []string{
				"kill:KILL QUERY 42",
				"close",
				"sql_mode",
				"set_sql_mode:SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY'",
			},
		},
		{
			name:             "non-read statement still runs keepBackslashEscapes on OnResultStart abort",
			script:           unparseableStmt,
			killOnCancel:     true,
			sqlModeAfterInit: "NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY",
			recordSQLMode:    true,
			stream:           func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:          sentinel,
			wantCtxCancel:    false,
			wantEvents: []string{
				"kill:KILL QUERY 42",
				"close",
				"sql_mode",
				"set_sql_mode:SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY'",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeAbortConnector{
				rowCount:         600,
				killErr:          tc.killErr,
				sqlModeAfterInit: tc.sqlModeAfterInit,
				recordSQLMode:    tc.recordSQLMode,
			}
			sqlDB := sql.OpenDB(conn)
			defer sqlDB.Close()

			d := &Driver{db: sqlDB, killOnCancel: tc.killOnCancel}
			sess, err := d.Session(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = sess.Close() }()

			stream := tc.stream()
			err = driver.QueryStream(context.Background(), sess, tc.script, tc.opts, stream)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QueryStream err = %v, want %v", err, tc.wantErr)
			}
			conn.mu.Lock()
			r := conn.lastRows
			events := slices.Clone(conn.events)
			conn.mu.Unlock()
			if r == nil {
				t.Fatal("expected QueryContext to be called")
			}
			r.mu.Lock()
			closed := r.closed
			closeCtxErr := r.closeCtxErr
			r.mu.Unlock()
			if !closed {
				t.Fatal("expected Rows.Close to be called")
			}
			if !slices.Equal(events, tc.wantEvents) {
				t.Fatalf("events = %v, want %v", events, tc.wantEvents)
			}
			if tc.wantCtxCancel {
				if !errors.Is(closeCtxErr, context.Canceled) {
					t.Fatalf("ctx.Err() inside Rows.Close() = %v, want context.Canceled", closeCtxErr)
				}
			} else if closeCtxErr != nil {
				t.Fatalf("ctx.Err() inside Rows.Close() = %v, want nil", closeCtxErr)
			}
			if tc.wantTruncated && (len(stream.ends) != 1 || !stream.ends[0].Truncated) {
				t.Fatalf("expected truncated result end, got %+v", stream.ends)
			}
		})
	}
}

type fakeBitConnector struct {
	total int
}

func (c *fakeBitConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeBitConn{total: c.total}, nil
}

func (*fakeBitConnector) Driver() sqldriver.Driver { return nil }

type fakeBitConn struct {
	total int
}

func (*fakeBitConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeBitConn) Close() error                           { return nil }
func (*fakeBitConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (c *fakeBitConn) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if strings.Contains(query, "@@SESSION.sql_mode") {
		return &fakeSimpleRows{
			cols: []string{"@@SESSION.sql_mode"},
			rows: [][]sqldriver.Value{{"ONLY_FULL_GROUP_BY"}},
		}, nil
	}
	return &fakeBitRows{total: c.total}, nil
}

type fakeBitRows struct {
	total int
	idx   int
}

func (*fakeBitRows) Columns() []string                     { return []string{"b"} }
func (*fakeBitRows) ColumnTypeDatabaseTypeName(int) string { return "BIT" }
func (*fakeBitRows) Close() error                          { return nil }

func (r *fakeBitRows) Next(dest []sqldriver.Value) error {
	if r.idx >= r.total {
		return io.EOF
	}
	i := r.idx
	r.idx++
	switch i % 4 {
	case 0:
		dest[0] = []byte(fmt.Sprintf("bytes-%d", i))
	case 1:
		// Non-[]byte driver value exercises database/sql's append-into-*[]byte path.
		dest[0] = fmt.Sprintf("str-%d", i)
	case 2:
		dest[0] = []byte{}
	case 3:
		dest[0] = nil
	}
	return nil
}

func TestQueryStreamBytesNoAlias(t *testing.T) {
	const total = 600
	sqlDB := sql.OpenDB(&fakeBitConnector{total: total})
	defer sqlDB.Close()

	sess, err := (&Driver{db: sqlDB}).Session(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	stream := &captureStream{}
	if err := driver.QueryStream(context.Background(), sess, "SELECT b FROM t;", driver.QueryOptions{}, stream); err != nil {
		t.Fatalf("QueryStream = %v", err)
	}
	if len(stream.rows) != total {
		t.Fatalf("rows = %d, want %d", len(stream.rows), total)
	}
	for i, row := range stream.rows {
		v := row[0]
		switch i % 4 {
		case 0:
			want := []byte(fmt.Sprintf("bytes-%d", i))
			if v.Kind != driver.Bytes || !bytes.Equal(v.Bytes, want) {
				t.Fatalf("row[%d] = %+v, want %q", i, v, want)
			}
		case 1:
			want := []byte(fmt.Sprintf("str-%d", i))
			if v.Kind != driver.Bytes || !bytes.Equal(v.Bytes, want) {
				t.Fatalf("row[%d] = %+v, want %q", i, v, want)
			}
		case 2:
			if v.Kind != driver.Bytes || v.Bytes == nil || len(v.Bytes) != 0 {
				t.Fatalf("row[%d] = %+v, want empty non-nil bytes", i, v)
			}
		case 3:
			if v.Kind != driver.Null {
				t.Fatalf("row[%d] = %+v, want NULL", i, v)
			}
		}
	}
}
