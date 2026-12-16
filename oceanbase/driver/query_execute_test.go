package driver

import (
	"bytes"
	"context"
	"crypto/md5"
	"database/sql"
	sqldriver "database/sql/driver"
	"encoding/json"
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

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	oceanbaseanalysis "github.com/bytebase/omni/oceanbase/analysis"
	"github.com/bytebase/omni/oceanbase/internal/testcontainer"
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

	// 1. Execute: transactional commit with ReadCommitted, rollback on error,
	// auto-commit partial commit, and DELIMITER procedure.
	txLog := &stepLogger{}
	const setupScript = "CREATE TABLE items (id INT AUTO_INCREMENT PRIMARY KEY, note VARCHAR(64));\nINSERT INTO items VALUES (1, 'a'), (2, 'b'), (3, 'c');\nUPDATE items SET note = 'z' WHERE id <= 2;"
	aff, err := d.Execute(ctx, setupScript, driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Isolation:   driver.ReadCommitted,
		Log:         txLog,
	})
	if err != nil || aff != 5 {
		t.Fatalf("Execute tx = (%d, %v)", aff, err)
	}
	wantSteps := []string{
		"tx:BEGIN",
		"exec[0:73]", "resp:0:[0]",
		"exec[73:128]", "resp:3:[3]",
		"exec[128:171]", "resp:2:[2]",
		"tx:COMMIT",
	}
	if !slices.Equal(txLog.steps, wantSteps) {
		t.Fatalf("tx steps = %v, want %v", txLog.steps, wantSteps)
	}

	rbLog := &stepLogger{}
	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (10, 'rb');\nINSERT INTO items VALUES (1, 'dup');", driver.ExecuteOptions{
		Transaction: driver.Transactional,
		Log:         rbLog,
	}); err == nil {
		t.Fatal("expected duplicate PK error")
	}
	if !slices.Contains(rbLog.steps, "tx:ROLLBACK") {
		t.Fatalf("missing rollback: %v", rbLog.steps)
	}

	if _, err := d.Execute(ctx, "INSERT INTO items VALUES (10, 'kept');\nINSERT INTO items VALUES (1, 'dup');", driver.ExecuteOptions{
		Transaction: driver.AutoCommit,
	}); err == nil {
		t.Fatal("expected duplicate PK error in auto-commit")
	}

	if _, err := d.Execute(ctx, "DELIMITER //\nCREATE PROCEDURE sp_items_count(OUT n INT)\nBEGIN\n  SELECT COUNT(*) INTO n FROM items;\nEND//\nDELIMITER ;\n", driver.ExecuteOptions{
		Transaction: driver.AutoCommit,
	}); err != nil {
		t.Fatalf("DELIMITER Execute failed: %v", err)
	}

	// 2. CountAffectedRows, Explain, ExplainJSON, and ColumnExtra.
	est, err := d.CountAffectedRows(ctx, "DELETE FROM items WHERE id <= 2;")
	if err != nil || est < 1 {
		t.Fatalf("CountAffectedRows = (%d, %v)", est, err)
	}
	for _, statement := range []string{"SELECT 1;", "SELECT * FROM items;"} {
		if _, err := d.CountAffectedRows(ctx, statement); err == nil || !strings.Contains(err.Error(), "expected an INSERT, UPDATE or DELETE") {
			t.Errorf("CountAffectedRows(%q) err = %v", statement, err)
		}
	}
	if _, err := d.CountAffectedRows(ctx, "DELETE FROM items WHERE id <= 2; SELECT 1;"); err == nil || !strings.Contains(err.Error(), "exactly one statement") {
		t.Errorf("CountAffectedRows of a script err = %v", err)
	}
	if err := d.Explain(ctx, "UPDATE items SET note = 'x' WHERE id = 1"); err != nil {
		t.Fatalf("Explain dry run failed: %v", err)
	}
	planJSON, err := d.ExplainJSON(ctx, "DELETE FROM items WHERE id = 1")
	if err != nil || !strings.Contains(planJSON, "EST.ROWS") {
		t.Fatalf("ExplainJSON = %q, %v", planJSON, err)
	}
	extra, err := d.ColumnExtra(ctx, "omni_qe_test", "items", "id")
	if err != nil || !strings.Contains(strings.ToLower(extra), "auto_increment") {
		t.Fatalf("ColumnExtra = %q, %v", extra, err)
	}

	// 3. Session.Query: types, limit rewrite, EXPLAIN FORMAT=JSON, truncation,
	// pre-validation, and runtime error wrapping.
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	res, err := sess.Query(ctx, `SELECT
		42 AS i,
		3.5 AS f,
		'hello' AS s,
		CAST('2026-03-04 05:06:07.123456' AS DATETIME(6)) AS dt,
		CAST(0xdeadbeef AS BINARY(4)) AS bin,
		CAST('' AS BINARY) AS empty_bin,
		NULL AS nul;`, driver.QueryOptions{})
	if err != nil || len(res) != 1 || res[0].Err != nil {
		t.Fatalf("types query = %+v, %v", res, err)
	}
	row := res[0].Rows[0]
	if row[0].Int64 != 42 || row[2].String != "hello" || row[3].Kind != driver.Timestamp || !bytes.Equal(row[4].Bytes, []byte{0xde, 0xad, 0xbe, 0xef}) || row[5].Kind != driver.Bytes || len(row[5].Bytes) != 0 || row[6].Kind != driver.Null {
		t.Fatalf("decoded row = %+v", row)
	}

	limRes, err := sess.Query(ctx, "SELECT id FROM items ORDER BY id;", driver.QueryOptions{Limit: 2})
	if err != nil || len(limRes[0].Rows) != 2 {
		t.Fatalf("limit query = %+v, %v", limRes, err)
	}

	jsonPlan, err := sess.Query(ctx, "SELECT note FROM items WHERE id > 1", driver.QueryOptions{
		Explain:       true,
		ExplainFormat: analysis.ExplainFormatJSON,
	})
	if err != nil || len(jsonPlan) != 1 || jsonPlan[0].Plan == nil || jsonPlan[0].Plan.Format != "JSON" {
		t.Fatalf("json explain = %+v, %v", jsonPlan, err)
	}
	var obPlan map[string]any
	var planBody strings.Builder
	for _, r := range jsonPlan[0].Rows {
		planBody.WriteString(r[0].String)
	}
	if err := json.Unmarshal([]byte(planBody.String()), &obPlan); err != nil || len(obPlan) == 0 {
		t.Fatalf("OceanBase json plan = %q, err = %v", planBody.String(), err)
	}

	if _, err := sess.Query(ctx, "SHOW TABLES;", driver.QueryOptions{Explain: true}); !errors.Is(err, oceanbaseanalysis.ErrNotExplainable) {
		t.Errorf("SHOW TABLES explain err = %v, want ErrNotExplainable", err)
	}
	if _, err := sess.Query(ctx, "EXPLAIN ANALYZE SELECT 1;", driver.QueryOptions{Explain: true}); err == nil {
		t.Error("EXPLAIN ANALYZE succeeded")
	}

	// Pre-validation rejects syntax errors before running earlier statements.
	if _, err := sess.Query(ctx, "INSERT INTO items VALUES (99, 'never'); SELECT FROM WHERE;", driver.QueryOptions{}); err == nil {
		t.Fatal("expected syntax error")
	}
	chkRes, err := sess.Query(ctx, "SELECT COUNT(*) FROM items WHERE id = 99;", driver.QueryOptions{})
	if err != nil || chkRes[0].Rows[0][0].Int64 != 0 {
		t.Fatalf("row 99 ran before syntax error: %+v, %v", chkRes, err)
	}

	// Runtime error wraps *mysql.MySQLError and stops the script.
	errRes, err := sess.Query(ctx, "SELECT 1;\nSELECT * FROM missing_tbl;\nSELECT 2;", driver.QueryOptions{})
	if err != nil || len(errRes) != 2 {
		t.Fatalf("runtime error script = %+v, %v", errRes, err)
	}
	var myErr *gomysql.MySQLError
	if !errors.As(errRes[1].Err, &myErr) || myErr.Number != 1146 {
		t.Fatalf("errRes[1].Err = %v, want MySQLError 1146", errRes[1].Err)
	}

	// MaxResultBytes truncates and continues to the next statement.
	truncRes, err := sess.Query(ctx, "SELECT id, repeat('x', 80) FROM items ORDER BY id;\nSELECT 7;", driver.QueryOptions{MaxResultBytes: 120})
	if err != nil || len(truncRes) != 2 || !truncRes[0].Truncated || len(truncRes[0].Rows) >= 4 || truncRes[1].Rows[0][0].Int64 != 7 {
		t.Fatalf("truncRes = %+v, %v", truncRes, err)
	}
}

// TestQueryExplainPlanFormat: OceanBase answers a plain EXPLAIN with its text
// table, whether an explain request wrote it or the caller did.
func TestQueryExplainPlanFormat(t *testing.T) {
	sqlDB := sql.OpenDB(rowsConnector{eventRowsDriver{}})
	defer sqlDB.Close()
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	sess := &session{driver: &Driver{db: sqlDB}, conn: conn}
	for statement, opts := range map[string]driver.QueryOptions{
		"SELECT 1":         {Explain: true},
		"EXPLAIN SELECT 1": {},
	} {
		results, err := sess.Query(context.Background(), statement, opts)
		if err != nil || len(results) != 1 || results[0].Err != nil {
			t.Fatalf("%q = %+v, %v", statement, results, err)
		}
		if want := (&driver.Plan{Format: "TEXT"}); results[0].Plan == nil || *results[0].Plan != *want {
			t.Errorf("%q: Plan = %+v, want %+v", statement, results[0].Plan, want)
		}
	}
}

// rowsConnector opens a test driver without registering it by name.
type rowsConnector struct{ d sqldriver.Driver }

func (c rowsConnector) Connect(context.Context) (sqldriver.Conn, error) { return c.d.Open("") }
func (c rowsConnector) Driver() sqldriver.Driver                        { return c.d }

// TestQueryKeepsOmniLexing: a query session turns ANSI_QUOTES and
// NO_BACKSLASH_ESCAPES off, with the sql_mode values that include them, and a
// gbk character_set_client back to utf8mb4, whether the server's default or a
// SET set them, so the server reads each statement as its query span does.
func TestQueryKeepsOmniLexing(t *testing.T) {
	ctx := context.Background()
	const dbName = "omni_qe_sql_mode"
	d := openTestDriver(t, dbName)
	execCorpus(t, d.db, "CREATE TABLE people (id INT, ssn VARCHAR(16));\n\nINSERT INTO people VALUES (1, '123-45-6789');")

	var globalMode string
	if err := d.db.QueryRowContext(ctx, "SELECT @@GLOBAL.sql_mode").Scan(&globalMode); err != nil {
		t.Fatal(err)
	}
	if _, err := d.db.ExecContext(ctx, "SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := d.db.ExecContext(context.Background(), "SET GLOBAL sql_mode = '"+globalMode+"'"); err != nil {
			t.Errorf("restore the global sql_mode: %v", err)
		}
	})
	// A connection opened after the SET GLOBAL takes the new mode.
	db := testcontainer.OpenWith(t, testcontainer.Options{Database: dbName})
	t.Cleanup(func() { _ = db.Close() })
	sess, err := (&Driver{db: db, databaseName: dbName}).Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	query := func(script string) []*driver.Result {
		t.Helper()
		res, err := sess.Query(ctx, script, driver.QueryOptions{})
		if err != nil {
			t.Fatalf("%q: %v", script, err)
		}
		return res
	}
	value := func(script string) string {
		t.Helper()
		res := query(script)
		if len(res) != 1 || res[0].Err != nil {
			t.Fatalf("%q = %+v", script, res)
		}
		return res[0].Rows[0][0].String
	}
	if got, want := value("SELECT @@sql_mode;"), "REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,STRICT_TRANS_TABLES"; got != want {
		t.Fatalf("session sql_mode = %q, want %q", got, want)
	}
	// The query span reads "ssn" as a string, and everything up to the comment
	// in the second statement as one string.
	reads := []struct{ script, want string }{
		{`SELECT "ssn" FROM people;`, "ssn"},
		{"SELECT 'x\\', ssn, ' -- '\n AS y FROM people;", "x', ssn, "},
	}
	for _, read := range reads {
		res := query(read.script)
		last := res[len(res)-1]
		if last.Err != nil {
			t.Errorf("%q = %+v", read.script, res)
		} else if len(last.Columns) != 1 || last.Rows[0][0].String != read.want {
			t.Errorf("%q returned %+v %+v, want the one string column %q", read.script, last.Columns, last.Rows, read.want)
		}
	}

	// No check follows a DML statement, so ROW_COUNT() still reads its count.
	if res := query("UPDATE people SET id = id + 1;\nSELECT ROW_COUNT();"); len(res) != 2 || res[1].Err != nil || res[1].Rows[0][0].Int64 != 1 {
		t.Errorf("ROW_COUNT() after UPDATE = %+v", res)
	}

	for _, set := range []struct{ script, variable, after string }{
		{"SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';\nSELECT 1;", "sql_mode", "ONLY_FULL_GROUP_BY"},
		{"SET sql_mode = 'ORACLE';\nSELECT 1;", "sql_mode", "PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER"},
		{"SET NAMES gbk;\nSELECT 1;", "character_set_client", "utf8mb4"},
		{"SET NAMES gbk;\nSELECT 1;", "character_set_connection", "utf8mb4"},
	} {
		res := query(set.script)
		if len(res) != 1 || !errors.Is(res[0].Err, errLexing) {
			t.Errorf("%q = %+v, want errLexing and the script stopped", set.script, res)
		}
		if got := value("SELECT @@" + set.variable + ";"); got != set.after {
			t.Errorf("%s after %q = %q, want %q", set.variable, set.script, got, set.after)
		}
	}
	// SET NAMES left the results in gbk, so only the column count is compared.
	gbkRead := "SELECT '中\\', ssn, ' -- '\n AS y FROM people;"
	if res := query(gbkRead); len(res) != 1 || res[0].Err != nil || len(res[0].Columns) != 1 {
		t.Errorf("%q = %+v, want the one string column", gbkRead, res)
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

const oceanbaseSeries1200SQL = `WITH d AS (
  SELECT 0 AS n UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
  UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9
),
nums AS (
  SELECT (a.n * 1000 + b.n * 100 + c.n * 10 + d.n) + 1 AS g
  FROM d a CROSS JOIN d b CROSS JOIN d c CROSS JOIN d
)
SELECT g, CONCAT('val-', g) AS label, UNHEX(MD5(CAST(g AS CHAR))) AS digest
FROM nums
WHERE g <= 1200
ORDER BY g;`

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_stream_batch")
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	stream := &captureStream{}
	if err := driver.QueryStream(ctx, sess, oceanbaseSeries1200SQL, driver.QueryOptions{}, stream); err != nil {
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
		g := i + 1
		if row[0].Kind != driver.Int64 || row[0].Int64 != int64(g) {
			t.Fatalf("row[%d][0] = %+v, want %d", i, row[0], g)
		}
		wantLabel := fmt.Sprintf("val-%d", g)
		if row[1].Kind != driver.String || row[1].String != wantLabel {
			t.Fatalf("row[%d][1] = %+v, want %q", i, row[1], wantLabel)
		}
		wantSum := md5.Sum([]byte(strconv.Itoa(g)))
		if row[2].Kind != driver.Bytes || !bytes.Equal(row[2].Bytes, wantSum[:]) {
			t.Fatalf("row[%d][2] = %+v, want %x", i, row[2], wantSum[:])
		}
	}

	results, err := sess.Query(ctx, oceanbaseSeries1200SQL, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		t.Fatalf("Session.Query = %+v, %v", results, err)
	}
	if !reflect.DeepEqual(results[0].Rows, stream.rows) {
		t.Fatalf("Session.Query rows differ from QueryStream rows (query=%d, stream=%d)", len(results[0].Rows), len(stream.rows))
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t, "omni_qe_stream_abort")
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sess.Close() }()

	sentinel := errors.New("stop after batch 1")
	stream := &captureStream{rowsErrAt: 1, rowsErr: sentinel}
	err = driver.QueryStream(ctx, sess, oceanbaseSeries1200SQL, driver.QueryOptions{}, stream)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 0 {
		t.Fatalf("callbacks = start:%d rows:%d end:%d, want 1/1/0", stream.startCalls, stream.rowsCalls, stream.endCalls)
	}
	if !slices.Equal(stream.batchSizes, []int{driver.DefaultStreamBatchRows}) {
		t.Fatalf("batchSizes = %v, want [%d]", stream.batchSizes, driver.DefaultStreamBatchRows)
	}

	// Abort a statement with checkLexing == true that turns on ANSI_QUOTES;
	// keepOmniLexing must restore omni lexing before returning the callback
	// error so a subsequent query on the same session succeeds.
	lexAbort := errors.New("abort lexing change")
	setStream := &captureStream{startErr: lexAbort}
	err = driver.QueryStream(ctx, sess, "SET SESSION sql_mode = 'ANSI_QUOTES,ONLY_FULL_GROUP_BY';", driver.QueryOptions{}, setStream)
	if !errors.Is(err, lexAbort) {
		t.Fatalf("SET QueryStream err = %v, want %v", err, lexAbort)
	}
	if setStream.startCalls != 1 || setStream.rowsCalls != 0 || setStream.endCalls != 0 {
		t.Fatalf("SET callbacks = start:%d rows:%d end:%d, want 1/0/0", setStream.startCalls, setStream.rowsCalls, setStream.endCalls)
	}

	after, err := sess.Query(ctx, `SELECT @@SESSION.sql_mode, "literal";`, driver.QueryOptions{})
	if err != nil || len(after) != 1 || after[0].Err != nil {
		t.Fatalf("query after aborted SET = %+v, %v", after, err)
	}
	if strings.Contains(after[0].Rows[0][0].String, "ANSI_QUOTES") {
		t.Fatalf("sql_mode after aborted SET still has ANSI_QUOTES: %q", after[0].Rows[0][0].String)
	}
	if after[0].Rows[0][1].String != "literal" {
		t.Fatalf("quoted string after aborted SET = %q, want %q", after[0].Rows[0][1].String, "literal")
	}
}

type fakeAbortConnector struct {
	rowCount  int
	killErr   error
	mu        sync.Mutex
	events    []string
	lexChecks int
	lastRows  *fakeAbortRows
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
	}
	return sqldriver.RowsAffected(0), nil
}

func (f *fakeAbortConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if strings.Contains(query, "SELECT CONNECTION_ID()") {
		return &fakeAbortMetaRows{
			cols: []string{"CONNECTION_ID()"},
			rows: [][]sqldriver.Value{{"99"}},
		}, nil
	}
	if strings.Contains(query, "@@SESSION.sql_mode") {
		f.c.mu.Lock()
		f.c.lexChecks++
		f.c.mu.Unlock()
		return &fakeAbortMetaRows{
			cols: []string{"sql_mode", "client", "connection"},
			rows: [][]sqldriver.Value{{"ONLY_FULL_GROUP_BY", "utf8mb4", "utf8mb4"}},
		}, nil
	}
	r := &fakeAbortRows{c: f.c, ctx: ctx, total: f.c.rowCount}
	f.c.mu.Lock()
	f.c.lastRows = r
	f.c.mu.Unlock()
	return r, nil
}

type fakeAbortMetaRows struct {
	cols []string
	rows [][]sqldriver.Value
	idx  int
}

func (r *fakeAbortMetaRows) Columns() []string { return r.cols }
func (*fakeAbortMetaRows) Close() error        { return nil }
func (r *fakeAbortMetaRows) Next(dest []sqldriver.Value) error {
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
	cases := []struct {
		name          string
		statement     string
		killOnCancel  bool
		killErr       error
		opts          driver.QueryOptions
		stream        func() *captureStream
		wantErr       error
		wantCtxCancel bool
		wantEvents    []string
		wantTruncated bool
		wantLexChecks int
	}{
		{
			name:          "OpenDB OnResultStart error cancels stmtCtx before Close",
			statement:     "SELECT 1;",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
			wantLexChecks: 1,
		},
		{
			name:          "OpenDB OnRows error cancels stmtCtx before Close",
			statement:     "SELECT 1;",
			killOnCancel:  false,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"close"},
			wantLexChecks: 1,
		},
		{
			name:          "killOnCancel OnResultStart error sends KILL QUERY before Close without cancelling stmtCtx",
			statement:     "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 99", "close"},
			wantLexChecks: 1,
		},
		{
			name:          "killOnCancel OnRows error sends KILL QUERY before Close without cancelling stmtCtx",
			statement:     "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 99", "close"},
			wantLexChecks: 1,
		},
		{
			name:          "killOnCancel falls back to cancelling stmtCtx when KILL QUERY fails",
			statement:     "SELECT 1;",
			killOnCancel:  true,
			killErr:       errors.New("kill denied"),
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
			wantEvents:    []string{"kill:KILL QUERY 99", "close"},
			wantLexChecks: 1,
		},
		{
			name:          "checkLexing statement still runs keepOmniLexing on OnRows abort",
			statement:     "EXPLAIN INTO plan_table SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: false,
			wantEvents:    []string{"kill:KILL QUERY 99", "close"},
			wantLexChecks: 2,
		},
		{
			name:          "normal completion closes without KILL QUERY or cancel",
			statement:     "SELECT 1;",
			killOnCancel:  true,
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
			wantLexChecks: 1,
		},
		{
			name:          "MaxResultBytes truncation closes without KILL QUERY or cancel",
			statement:     "SELECT 1;",
			killOnCancel:  true,
			opts:          driver.QueryOptions{MaxResultBytes: 120},
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantEvents:    []string{"close"},
			wantTruncated: true,
			wantLexChecks: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeAbortConnector{rowCount: 600, killErr: tc.killErr}
			sqlDB := sql.OpenDB(conn)
			defer sqlDB.Close()

			d := &Driver{db: sqlDB, killOnCancel: tc.killOnCancel}
			sess, err := d.Session(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = sess.Close() }()

			stream := tc.stream()
			err = driver.QueryStream(context.Background(), sess, tc.statement, tc.opts, stream)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QueryStream err = %v, want %v", err, tc.wantErr)
			}
			conn.mu.Lock()
			r := conn.lastRows
			events := slices.Clone(conn.events)
			lexChecks := conn.lexChecks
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
			if lexChecks != tc.wantLexChecks {
				t.Fatalf("keepOmniLexing checks = %d, want %d", lexChecks, tc.wantLexChecks)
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
