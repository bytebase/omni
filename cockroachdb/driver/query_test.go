package driver

import (
	"bytes"
	"context"
	"crypto/md5"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/bytebase/omni/analysis"
	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	"github.com/bytebase/omni/driver"
)

func TestQuery(t *testing.T) {
	d := openTestDriver(t)
	mustExec(t, d.db, `
CREATE SCHEMA app;
CREATE TABLE app.people (
    id INT8 PRIMARY KEY,
    name STRING NOT NULL,
    active BOOL,
    amount DECIMAL(10, 2),
    ratio FLOAT8,
    born DATE,
    at TIMESTAMP,
    at_tz TIMESTAMPTZ
);
INSERT INTO app.people VALUES
    (1, 'one', true, 10.50, 1.5, '2020-01-02', '2024-01-01 00:00:00', '2024-01-01 00:00:00+00'),
    (2, 'two', false, 20.25, 2.5, '2021-02-03', '2024-01-02 00:00:00', '2024-01-02 00:00:00+00');
CREATE SCHEMA other;
CREATE TABLE other.thing (v INT8);
INSERT INTO other.thing VALUES (7);`)

	ctx := context.Background()
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	t.Run("rows and types", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT id, name, active, amount, ratio, born, at, at_tz FROM app.people ORDER BY id;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 {
			t.Fatalf("results = %d, want 1", len(results))
		}
		res := results[0]
		if res.Err != nil {
			t.Fatal(res.Err)
		}
		if len(res.Columns) != 8 || len(res.Rows) != 2 {
			t.Fatalf("columns/rows = %d/%d, want 8/2", len(res.Columns), len(res.Rows))
		}
		if got := res.Rows[0][0]; got.Kind != driver.Int64 || got.Int64 != 1 {
			t.Errorf("id = %+v, want int64 1", got)
		}
		if got := res.Rows[0][1]; got.Kind != driver.String || got.String != "one" {
			t.Errorf("name = %+v, want string one", got)
		}
		if got := res.Rows[0][2]; got.Kind != driver.Bool || !got.Bool {
			t.Errorf("active = %+v, want bool true", got)
		}
		if got := res.Rows[0][3]; got.Kind != driver.String || got.String != "10.50" {
			t.Errorf("amount = %+v, want string 10.50", got)
		}
		if got := res.Rows[0][4]; got.Kind != driver.Float64 || got.Float64 != 1.5 {
			t.Errorf("ratio = %+v, want double 1.5", got)
		}
		if got := res.Rows[0][5]; got.Kind != driver.String || got.String != "2020-01-02" {
			t.Errorf("born = %+v, want string 2020-01-02", got)
		}
		if got := res.Rows[0][6]; got.Kind != driver.Timestamp {
			t.Errorf("at = %+v, want timestamp", got)
		}
		if got := res.Rows[0][7]; got.Kind != driver.TimestampTZ {
			t.Errorf("at_tz = %+v, want timestamp with time zone", got)
		}
	})

	t.Run("limit", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT id, name FROM app.people ORDER BY id;", driver.QueryOptions{Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if len(results[0].Rows) != 1 {
			t.Fatalf("rows = %d, want 1", len(results[0].Rows))
		}
		if !strings.Contains(strings.ToUpper(results[0].Statement), "LIMIT 1") {
			t.Errorf("statement = %q, want a LIMIT 1 rewrite", results[0].Statement)
		}
	})

	t.Run("explain json", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT id FROM app.people;", driver.QueryOptions{Explain: true, ExplainFormat: analysis.ExplainFormatJSON})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		res := results[0]
		if len(res.Columns) != 1 || res.Columns[0].Name != "plan" {
			t.Fatalf("columns = %+v, want one plan column", res.Columns)
		}
		if len(res.Rows) != 1 || res.Rows[0][0].Kind != driver.String || !strings.Contains(res.Rows[0][0].String, "processors") {
			t.Fatalf("plan = %+v, want the decoded DISTSQL JSON", res.Rows)
		}
		if res.Plan == nil || res.Plan.Format != "JSON" || res.Plan.Executed {
			t.Errorf("plan metadata = %+v, want a JSON plan that did not execute", res.Plan)
		}
	})

	t.Run("schema", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT v FROM thing;", driver.QueryOptions{Schema: "other"})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if got := results[0].Rows[0][0]; got.Kind != driver.Int64 || got.Int64 != 7 {
			t.Errorf("v = %+v, want int64 7", got)
		}
	})

	t.Run("bytes", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT 'abc'::BYTES AS b, ''::BYTES AS empty;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		got := results[0].Rows[0]
		if got[0].Kind != driver.Bytes || string(got[0].Bytes) != "abc" {
			t.Errorf("b = %+v, want bytes abc", got[0])
		}
		if got[1].Kind != driver.Bytes || len(got[1].Bytes) != 0 {
			t.Errorf("empty = %+v, want empty bytes", got[1])
		}
	})

	t.Run("affected rows", func(t *testing.T) {
		results, err := session.Query(ctx, "UPDATE app.people SET name = name WHERE id = 1;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if results[0].AffectedRows == nil || *results[0].AffectedRows != 1 {
			t.Errorf("affected rows = %v, want 1", results[0].AffectedRows)
		}
	})

	t.Run("returning", func(t *testing.T) {
		results, err := session.Query(ctx, "INSERT INTO app.people (id, name) VALUES (3, 'three') RETURNING id, name;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		res := results[0]
		if len(res.Columns) != 2 || len(res.Rows) != 1 {
			t.Fatalf("columns/rows = %d/%d, want 2/1", len(res.Columns), len(res.Rows))
		}
		if got := res.Rows[0][0]; got.Kind != driver.Int64 || got.Int64 != 3 {
			t.Errorf("id = %+v, want int64 3", got)
		}
		if got := res.Rows[0][1]; got.Kind != driver.String || got.String != "three" {
			t.Errorf("name = %+v, want string three", got)
		}
	})

	t.Run("mutating CTE", func(t *testing.T) {
		results, err := session.Query(ctx, "WITH d AS (DELETE FROM app.people WHERE id = 3 RETURNING id) SELECT count(*) FROM d;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if len(results[0].Columns) != 1 || len(results[0].Rows) != 1 {
			t.Fatalf("columns/rows = %+v/%+v, want one of each", results[0].Columns, results[0].Rows)
		}
		if got := results[0].Rows[0][0]; got.Kind != driver.Int64 || got.Int64 != 1 {
			t.Errorf("count = %+v, want int64 1", got)
		}
	})

	t.Run("cockroach syntax", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT 1:::INT8 AS v; SHOW CLUSTER SETTING version;", driver.QueryOptions{Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 || results[0].Err != nil || results[1].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if got := results[0].Rows[0][0]; got.Kind != driver.Int64 || got.Int64 != 1 {
			t.Errorf("v = %+v, want int64 1", got)
		}
		if len(results[1].Rows) != 1 {
			t.Errorf("SHOW CLUSTER SETTING rows = %d, want 1", len(results[1].Rows))
		}
	})

	t.Run("native explain", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT 1:::INT8;", driver.QueryOptions{Explain: true, ExplainFormat: analysis.ExplainFormatJSON})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if len(results[0].Rows) != 1 || results[0].Plan == nil || results[0].Plan.Format != "JSON" {
			t.Fatalf("plan = %+v/%+v, want a JSON plan", results[0].Rows, results[0].Plan)
		}
	})

	t.Run("error stops the script", func(t *testing.T) {
		results, err := session.Query(ctx, "SELECT 1; SELECT * FROM app.missing; SELECT 3;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 {
			t.Fatalf("results = %d, want 2", len(results))
		}
		if results[0].Err != nil {
			t.Errorf("first statement: %v", results[0].Err)
		}
		if results[1].Err == nil || !strings.Contains(results[1].Err.Error(), "missing") {
			t.Errorf("second statement error = %v, want the missing table", results[1].Err)
		}
	})

	t.Run("time zone", func(t *testing.T) {
		results, err := session.Query(ctx, "SET TIME ZONE 'America/New_York'; SELECT at_tz FROM app.people WHERE id = 1;", driver.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 || results[1].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		got := results[1].Rows[0][0]
		if got.Kind != driver.TimestampTZ {
			t.Fatalf("at_tz = %+v, want timestamp with time zone", got)
		}
		zone, offset := got.Time.Zone()
		if zone != "EST" && zone != "EDT" {
			t.Errorf("zone = %q, want America/New_York's abbreviation", zone)
		}
		if offset != -5*60*60 && offset != -4*60*60 {
			t.Errorf("offset = %d, want -5h or -4h", offset)
		}
	})
}

func TestPadZeroes(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"00:00:01.5", "00:00:01.500000"},
		{"-00:00:01.5", "-00:00:01.500000"},
		{"00:00:01.5+02", "00:00:01.500000+02"},
		{"-00:00:01.5-02", "-00:00:01.500000-02"},
		{"00:00:01", "00:00:01"},
	} {
		if got := padZeroes(tc.in, 6); got != tc.want {
			t.Errorf("padZeroes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestQueryOutOfRangeTimestamps pins that a timestamp google.protobuf.Timestamp
// cannot hold comes back as the server's own text for it.
func TestQueryOutOfRangeTimestamps(t *testing.T) {
	d := openTestDriver(t)
	ctx := context.Background()
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	results, err := session.Query(ctx, `SET TIME ZONE 'Asia/Kolkata'; SELECT
		'0100-01-01 BC'::TIMESTAMP, '0100-01-01 BC'::TIMESTAMP::STRING,
		'10000-01-01 00:00:00'::TIMESTAMP, '10000-01-01 00:00:00'::TIMESTAMP::STRING,
		'0001-06-15 10:00:00.5+00 BC'::TIMESTAMPTZ, '0001-06-15 10:00:00.5+00 BC'::TIMESTAMPTZ::STRING,
		'0001-01-01 00:00:00+14'::TIMESTAMPTZ, '0001-01-01 00:00:00+14'::TIMESTAMPTZ::STRING,
		'0001-01-01 00:00:00+00'::TIMESTAMPTZ`, driver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	res := results[len(results)-1]
	if res.Err != nil || len(res.Rows) != 1 {
		t.Fatalf("result = %+v", res)
	}
	row := res.Rows[0]
	for i := 0; i < 8; i += 2 {
		if row[i].Kind != driver.String || row[i].String != row[i+1].String {
			t.Errorf("column %d = %+v, want the string %q", i, row[i], row[i+1].String)
		}
	}
	if row[8].Kind != driver.TimestampTZ {
		t.Errorf("an instant in year 1 UTC = %+v, want a TimestampTZ", row[8])
	}
}

func TestConvertValueMatchesTextOutput(t *testing.T) {
	for _, tc := range []struct {
		typeName string
		value    any
		want     driver.Value
	}{
		{"DATE", &pgtype.Date{Time: time.Date(-43, 3, 15, 0, 0, 0, 0, time.UTC), Valid: true}, driver.Value{Kind: driver.String, String: "0044-03-15 BC"}},
		{"DATE", &pgtype.Date{Time: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}, driver.Value{Kind: driver.String, String: "0001-01-01"}},
		{"FLOAT4", &sql.NullFloat64{Float64: float64(float32(0.1)), Valid: true}, driver.Value{Kind: driver.Float64, Float64: 0.1}},
		{"FLOAT8", &sql.NullFloat64{Float64: 0.1, Valid: true}, driver.Value{Kind: driver.Float64, Float64: 0.1}},
	} {
		got := convertValue(tc.typeName, nil, tc.value, time.UTC)
		if got.Kind != tc.want.Kind || got.String != tc.want.String || got.Float64 != tc.want.Float64 {
			t.Errorf("convertValue(%s) = %+v, want %+v", tc.typeName, got, tc.want)
		}
	}
}

// TestReturnsRows pins the result-set decision Query reads without a server:
// EXPLAIN ANALYZE of a mutation returns rows, and so does CockroachDB's own
// syntax the PostgreSQL grammar rejects.
func TestReturnsRows(t *testing.T) {
	for _, statement := range []string{
		"EXPLAIN ANALYZE UPDATE t SET v = v + 1",
		"SHOW CLUSTER SETTING version",
		"SHOW CREATE TABLE app.people",
		"SELECT 1:::INT8",
	} {
		returnsData, err := crrawanalysis.ReturnsRows(statement)
		if err != nil {
			t.Errorf("%s: %v", statement, err)
			continue
		}
		if !returnsData {
			t.Errorf("%s: returnsData = false, want true", statement)
		}
	}
}

func TestDescribeExplain(t *testing.T) {
	for _, tc := range []struct {
		statement string
		format    string
		executed  bool
		ok        bool
	}{
		{"SELECT 1", "", false, false},
		{"EXPLAIN SELECT 1", "TEXT", false, true},
		{"EXPLAIN (DISTSQL) SELECT 1", "TEXT", false, true},
		{"EXPLAIN ANALYZE SELECT 1", "TEXT", true, true},
	} {
		format, executed, ok := describeExplain(tc.statement)
		if format != tc.format || executed != tc.executed || ok != tc.ok {
			t.Errorf("%s: got (%q,%v,%v), want (%q,%v,%v)", tc.statement, format, executed, ok, tc.format, tc.executed, tc.ok)
		}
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

func TestQueryStreamOverBatchSize(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	const querySQL = `SELECT g, 'val-' || g::STRING AS label, decode(md5(g::STRING), 'hex') AS digest FROM generate_series(1, 1200) AS g ORDER BY g;`
	stream := &captureStream{}
	if err := driver.QueryStream(ctx, sess, querySQL, driver.QueryOptions{}, stream); err != nil {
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

	results, err := sess.Query(ctx, querySQL, driver.QueryOptions{})
	if err != nil || len(results) != 1 || results[0].Err != nil {
		t.Fatalf("Session.Query = %+v, %v", results, err)
	}
	if !reflect.DeepEqual(results[0].Rows, stream.rows) {
		t.Fatalf("Session.Query rows differ from QueryStream rows (query=%d, stream=%d)", len(results[0].Rows), len(stream.rows))
	}
}

func TestQueryStreamCallbackAbort(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	sess, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}

	sentinel := errors.New("stop after batch 1")
	stream := &captureStream{rowsErrAt: 1, rowsErr: sentinel}
	err = driver.QueryStream(ctx, sess, "SELECT g, 'val-' || g::STRING FROM generate_series(1, 1200) AS g ORDER BY g;", driver.QueryOptions{}, stream)
	if !errors.Is(err, sentinel) {
		t.Fatalf("QueryStream err = %v, want %v", err, sentinel)
	}
	if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 0 {
		t.Fatalf("callbacks = start:%d rows:%d end:%d, want 1/1/0", stream.startCalls, stream.rowsCalls, stream.endCalls)
	}
	if !slices.Equal(stream.batchSizes, []int{driver.DefaultStreamBatchRows}) {
		t.Fatalf("batchSizes = %v, want [%d]", stream.batchSizes, driver.DefaultStreamBatchRows)
	}
	_ = sess.Close()

	fresh, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	res, err := fresh.Query(ctx, "SELECT 1;", driver.QueryOptions{})
	if err != nil || len(res) != 1 || res[0].Err != nil || len(res[0].Rows) != 1 || res[0].Rows[0][0].Int64 != 1 {
		t.Fatalf("fresh session Query = %+v, %v", res, err)
	}
}

type fakeCRDBConnector struct {
	rowCount           int
	failQueryAttempts  int
	failMidRowAttempt1 int
	retryErr           error
	mu                 sync.Mutex
	attempts           int
	lastRows           *fakeCRDBRows
}

func (c *fakeCRDBConnector) Connect(context.Context) (sqldriver.Conn, error) {
	return &fakeCRDBConn{c: c}, nil
}

func (*fakeCRDBConnector) Driver() sqldriver.Driver { return nil }

type fakeCRDBConn struct {
	c *fakeCRDBConnector
}

func (*fakeCRDBConn) Prepare(string) (sqldriver.Stmt, error) { return nil, sqldriver.ErrSkip }
func (*fakeCRDBConn) Close() error                           { return nil }
func (*fakeCRDBConn) Begin() (sqldriver.Tx, error)           { return nil, sqldriver.ErrSkip }

func (f *fakeCRDBConn) QueryContext(ctx context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	if query == "SHOW timezone" {
		return &fakeTimezoneRows{}, nil
	}
	f.c.mu.Lock()
	f.c.attempts++
	attempt := f.c.attempts
	f.c.mu.Unlock()

	if attempt <= f.c.failQueryAttempts {
		return nil, f.c.retryErr
	}
	failAfter := 0
	if attempt == 1 && f.c.failMidRowAttempt1 > 0 {
		failAfter = f.c.failMidRowAttempt1
	}
	r := &fakeCRDBRows{
		ctx:       ctx,
		attempt:   attempt,
		total:     f.c.rowCount,
		failAfter: failAfter,
		failErr:   f.c.retryErr,
	}
	f.c.mu.Lock()
	f.c.lastRows = r
	f.c.mu.Unlock()
	return r, nil
}

type fakeTimezoneRows struct{ done bool }

func (*fakeTimezoneRows) Columns() []string { return []string{"TimeZone"} }
func (*fakeTimezoneRows) Close() error      { return nil }
func (r *fakeTimezoneRows) Next(dest []sqldriver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = "UTC"
	return nil
}

type fakeCRDBRows struct {
	ctx         context.Context
	attempt     int
	total       int
	failAfter   int
	failErr     error
	idx         int
	mu          sync.Mutex
	closed      bool
	closeCtxErr error
}

func (*fakeCRDBRows) Columns() []string { return []string{"id", "note"} }

func (*fakeCRDBRows) ColumnTypeDatabaseTypeName(index int) string {
	if index == 0 {
		return "INT8"
	}
	return "TEXT"
}

func (r *fakeCRDBRows) Next(dest []sqldriver.Value) error {
	if r.failAfter > 0 && r.idx >= r.failAfter {
		return r.failErr
	}
	if r.idx >= r.total {
		return io.EOF
	}
	r.idx++
	dest[0] = int64(r.attempt*1000 + r.idx)
	dest[1] = fmt.Sprintf("attempt-%d-row-%d", r.attempt, r.idx)
	return nil
}

func (r *fakeCRDBRows) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed {
		r.closed = true
		r.closeCtxErr = r.ctx.Err()
	}
	return nil
}

func TestQueryStreamCancelsStatementBeforeClose(t *testing.T) {
	sentinel := errors.New("abort consumer")
	cases := []struct {
		name          string
		opts          driver.QueryOptions
		stream        func() *captureStream
		wantErr       error
		wantCtxCancel bool
		wantTruncated bool
	}{
		{
			name:          "OnResultStart error cancels before Close",
			stream:        func() *captureStream { return &captureStream{startErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
		},
		{
			name:          "OnRows error cancels before Close",
			stream:        func() *captureStream { return &captureStream{rowsErrAt: 1, rowsErr: sentinel} },
			wantErr:       sentinel,
			wantCtxCancel: true,
		},
		{
			name:          "normal completion does not cancel before Close",
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
		},
		{
			name:          "MaxResultBytes truncation does not cancel before Close",
			opts:          driver.QueryOptions{MaxResultBytes: 120},
			stream:        func() *captureStream { return &captureStream{} },
			wantCtxCancel: false,
			wantTruncated: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &fakeCRDBConnector{rowCount: 600}
			sqlDB := sql.OpenDB(conn)
			defer sqlDB.Close()

			d := &Driver{db: sqlDB}
			sess, err := d.Session(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer sess.Close()

			stream := tc.stream()
			err = driver.QueryStream(context.Background(), sess, "SELECT 1;", tc.opts, stream)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QueryStream err = %v, want %v", err, tc.wantErr)
			}
			conn.mu.Lock()
			r := conn.lastRows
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

func TestQuerySerializationRetryParity(t *testing.T) {
	retryableErr := &pgconn.PgError{Code: "40001", Message: "restart transaction"}

	t.Run("Session.Query retries mid-stream 40001 and discards partial rows", func(t *testing.T) {
		conn := &fakeCRDBConnector{
			rowCount:           5,
			failMidRowAttempt1: 3,
			retryErr:           retryableErr,
		}
		sqlDB := sql.OpenDB(conn)
		defer sqlDB.Close()

		sess, err := (&Driver{db: sqlDB}).Session(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		results, err := sess.Query(context.Background(), "SELECT 1;", driver.QueryOptions{})
		if err != nil {
			t.Fatalf("Query err = %v", err)
		}
		if len(results) != 1 || results[0].Err != nil {
			t.Fatalf("results = %+v", results)
		}
		if conn.attempts != 2 {
			t.Fatalf("attempts = %d, want 2", conn.attempts)
		}
		if len(results[0].Rows) != 5 {
			t.Fatalf("row count = %d, want 5", len(results[0].Rows))
		}
		for i, row := range results[0].Rows {
			wantID := int64(2000 + i + 1)
			wantNote := fmt.Sprintf("attempt-2-row-%d", i+1)
			if row[0].Int64 != wantID || row[1].String != wantNote {
				t.Fatalf("row[%d] = %+v, want (%d, %q)", i, row, wantID, wantNote)
			}
		}
	})

	t.Run("Session.QueryStream retries 40001 before OnResultStart", func(t *testing.T) {
		conn := &fakeCRDBConnector{
			rowCount:          4,
			failQueryAttempts: 1,
			retryErr:          retryableErr,
		}
		sqlDB := sql.OpenDB(conn)
		defer sqlDB.Close()

		sess, err := (&Driver{db: sqlDB}).Session(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		stream := &captureStream{}
		if err := driver.QueryStream(context.Background(), sess, "SELECT 1;", driver.QueryOptions{}, stream); err != nil {
			t.Fatalf("QueryStream err = %v", err)
		}
		if conn.attempts != 2 {
			t.Fatalf("attempts = %d, want 2", conn.attempts)
		}
		if stream.startCalls != 1 || stream.endCalls != 1 || stream.ends[0].Err != nil {
			t.Fatalf("stream lifecycle = start:%d end:%d ends:%+v", stream.startCalls, stream.endCalls, stream.ends)
		}
		if len(stream.rows) != 4 || stream.rows[0][0].Int64 != 2001 {
			t.Fatalf("rows = %+v, want 4 rows from attempt 2", stream.rows)
		}
	})

	t.Run("Session.QueryStream does not retry 40001 after OnResultStart and OnRows", func(t *testing.T) {
		conn := &fakeCRDBConnector{
			rowCount:           600,
			failMidRowAttempt1: driver.DefaultStreamBatchRows + 3,
			retryErr:           retryableErr,
		}
		sqlDB := sql.OpenDB(conn)
		defer sqlDB.Close()

		sess, err := (&Driver{db: sqlDB}).Session(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()

		stream := &captureStream{}
		if err := driver.QueryStream(context.Background(), sess, "SELECT 1;", driver.QueryOptions{}, stream); err != nil {
			t.Fatalf("QueryStream err = %v", err)
		}
		if conn.attempts != 1 {
			t.Fatalf("attempts = %d, want 1 (must not retry after OnResultStart)", conn.attempts)
		}
		if stream.startCalls != 1 || stream.rowsCalls != 1 || stream.endCalls != 1 {
			t.Fatalf("stream lifecycle = start:%d rows:%d end:%d, want 1/1/1", stream.startCalls, stream.rowsCalls, stream.endCalls)
		}
		var pgErr *pgconn.PgError
		if !errors.As(stream.ends[0].Err, &pgErr) || pgErr.Code != "40001" {
			t.Fatalf("ends[0].Err = %v, want SQLSTATE 40001", stream.ends[0].Err)
		}
	})
}
