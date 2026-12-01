package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	omnidriver "github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/oracle/internal/testcontainer"
)

const undecodable = "the Oracle client cannot decode this result"

// TestQueryRecoversAClientPanic holds a client panic, in the first fetch or a
// later one, to the statement's error, and the panicking connection to being
// dropped rather than used again.
func TestQueryRecoversAClientPanic(t *testing.T) {
	ctx := context.Background()
	c := &fakeConnector{}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db, databaseName: "APP"}
	wantUndecodable := func(query string, results []*omnidriver.Result) {
		t.Helper()
		if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), undecodable) {
			t.Fatalf("%s: results = %+v, want the client's panic as the error", query, results)
		}
	}

	wantUndecodable("first fetch", queryAndClose(t, d, "SELECT P FROM FIRST_FETCH", omnidriver.QueryOptions{}))
	// A query that switches schema makes Close switch it back.
	wantUndecodable("later fetch", queryAndClose(t, d, "SELECT P FROM LATER_FETCH", omnidriver.QueryOptions{Schema: "OTHER"}))

	s, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	results, err := s.Query(ctx, "SELECT P FROM FIRST_FETCH", omnidriver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wantUndecodable("first fetch", results)
	results, err = s.Query(ctx, "SELECT 1 FROM DUAL", omnidriver.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !errors.Is(results[0].Err, sqldriver.ErrBadConn) {
		t.Fatalf("the session's next query: %+v, want a bad connection", results)
	}
	_ = s.Close()

	results = queryAndClose(t, d, "SELECT 1 FROM DUAL", omnidriver.QueryOptions{})
	if len(results) != 1 || results[0].Err != nil || len(results[0].Rows) != 1 {
		t.Fatalf("a query after the panics: %+v", results)
	}
	if c.opened != 4 || c.closed != 3 || c.usedAfterPanic {
		t.Errorf("opened %d connections, closed %d, used one after its panic %v; want 4, 3, false", c.opened, c.closed, c.usedAfterPanic)
	}
}

// TestLiveQueryObjectTypeColumn holds a query of a user-defined object type's
// value, which go-ora panics decoding, to a statement error. A tape records
// what go-ora answered, so no replay reaches the panic: this test runs only
// against the pinned server.
func TestLiveQueryObjectTypeColumn(t *testing.T) {
	ctx := context.Background()
	live := testcontainer.LiveConnector(t, "system")
	db := sql.OpenDB(wrappingConnector{live})
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	d := &Driver{db: db}

	drop := func() {
		_, _ = db.ExecContext(ctx, "DROP TABLE OMNI_UDT_ROWS PURGE")
		_, _ = db.ExecContext(ctx, "DROP TYPE OMNI_UDT_POINT")
	}
	drop()
	t.Cleanup(drop)
	for _, statement := range []string{
		"CREATE TYPE OMNI_UDT_POINT AS OBJECT (X NUMBER, Y NUMBER)",
		"CREATE TABLE OMNI_UDT_ROWS (ID NUMBER, P OMNI_UDT_POINT)",
		"INSERT INTO OMNI_UDT_ROWS VALUES (1, OMNI_UDT_POINT(1, 2))",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	results := queryAndClose(t, d, "SELECT ID, P FROM OMNI_UDT_ROWS", omnidriver.QueryOptions{})
	if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), undecodable) {
		t.Fatalf("results = %+v, want the client's panic as the error", results)
	}
	results = queryAndClose(t, d, "SELECT ID FROM OMNI_UDT_ROWS", omnidriver.QueryOptions{})
	if len(results) != 1 || results[0].Err != nil || len(results[0].Rows) != 1 {
		t.Fatalf("a query after the panic: %+v", results)
	}
}

// queryAndClose runs query on a new session and closes it, failing t if Close
// does not return.
func queryAndClose(t *testing.T, d *Driver, query string, opts omnidriver.QueryOptions) []*omnidriver.Result {
	t.Helper()
	ctx := context.Background()
	s, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	results, err := s.Query(ctx, query, opts)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan struct{})
	go func() {
		_ = s.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(30 * time.Second):
		t.Fatalf("%s: the session did not close", query)
	}
	return results
}

type wrappingConnector struct{ sqldriver.Connector }

func (c wrappingConnector) Connect(ctx context.Context) (sqldriver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &recoveringConn{clientConn: conn.(clientConn)}, nil
}

// fakeConnector opens connections whose queries panic as go-ora's do.
type fakeConnector struct {
	opened, closed int
	usedAfterPanic bool
}

func (c *fakeConnector) Connect(context.Context) (sqldriver.Conn, error) {
	c.opened++
	return &recoveringConn{clientConn: &fakeConn{connector: c}}, nil
}

func (*fakeConnector) Driver() sqldriver.Driver { return nil }

type fakeConn struct {
	clientConn
	connector *fakeConnector
	panicked  bool
}

func (c *fakeConn) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	c.use()
	switch query {
	case "SELECT P FROM FIRST_FETCH":
		c.panicked = true
		panic("runtime error: invalid memory address or nil pointer dereference")
	case "SELECT P FROM LATER_FETCH":
		return &fakeRows{conn: c, panics: true}, nil
	}
	return &fakeRows{conn: c}, nil
}

func (c *fakeConn) ExecContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Result, error) {
	c.use()
	return sqldriver.ResultNoRows, nil
}

func (c *fakeConn) use() {
	if c.panicked {
		c.connector.usedAfterPanic = true
	}
}

func (*fakeConn) ResetSession(context.Context) error { return nil }

func (c *fakeConn) Close() error {
	c.connector.closed++
	return nil
}

type fakeRows struct {
	clientRows
	conn   *fakeConn
	panics bool
	read   bool
}

func (*fakeRows) Columns() []string { return []string{"P"} }
func (*fakeRows) Close() error      { return nil }

func (r *fakeRows) Next(dest []sqldriver.Value) error {
	if r.panics {
		r.conn.panicked = true
		panic("runtime error: invalid memory address or nil pointer dereference")
	}
	if r.read {
		return io.EOF
	}
	r.read = true
	dest[0] = "1"
	return nil
}

func (*fakeRows) HasNextResultSet() bool                            { return false }
func (*fakeRows) NextResultSet() error                              { return io.EOF }
func (*fakeRows) ColumnTypeDatabaseTypeName(int) string             { return "NUMBER" }
func (*fakeRows) ColumnTypeLength(int) (int64, bool)                { return 0, false }
func (*fakeRows) ColumnTypeNullable(int) (bool, bool)               { return true, true }
func (*fakeRows) ColumnTypePrecisionScale(int) (int64, int64, bool) { return 0, 0, false }
func (*fakeRows) ColumnTypeScanType(int) reflect.Type               { return reflect.TypeFor[string]() }
