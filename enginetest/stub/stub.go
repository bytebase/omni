// Package stub is a scripted database server, for a test of what a driver does
// with an answer no pinned server gives.
package stub

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// A Server is scripted and speaks as MySQL's protocol does: a request
// holds one or more statements joined by ";\n", each answered with a result set
// of its own, and a statement that fails ends the request.
type Server struct {
	// Answer states a query's columns and rows, or its error. The query's
	// arguments are written into it.
	Answer func(query string) ([]string, [][]sqldriver.Value, error)
	// Requests are the queries received, in order, several statements to one
	// where the driver joined them.
	Requests []string
}

// Open returns a connection to s, closed when t ends. Every Exec
// succeeds.
func (s *Server) Open(t testing.TB) *sql.DB {
	t.Helper()
	db := sql.OpenDB(stubConnector{s})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type stubConnector struct{ stub *Server }

func (c stubConnector) Connect(context.Context) (sqldriver.Conn, error) { return stubConn(c), nil }
func (stubConnector) Driver() sqldriver.Driver                          { return nil }

type stubConn struct{ stub *Server }

func (stubConn) Prepare(string) (sqldriver.Stmt, error) {
	return nil, errors.New("prepare is not supported")
}
func (stubConn) Close() error { return nil }
func (stubConn) Begin() (sqldriver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (stubConn) ExecContext(context.Context, string, []sqldriver.NamedValue) (sqldriver.Result, error) {
	return sqldriver.ResultNoRows, nil
}

func (c stubConn) QueryContext(_ context.Context, query string, args []sqldriver.NamedValue) (sqldriver.Rows, error) {
	for _, arg := range args {
		query = strings.Replace(query, "?", fmt.Sprintf("'%v'", arg.Value), 1)
	}
	c.stub.Requests = append(c.stub.Requests, query)
	rows := &stubRows{stub: c.stub, statements: strings.Split(query, ";\n")}
	if err := rows.NextResultSet(); err != nil {
		return nil, err
	}
	return rows, nil
}

type stubRows struct {
	stub       *Server
	statements []string
	columns    []string
	rows       [][]sqldriver.Value
}

func (r *stubRows) Columns() []string      { return r.columns }
func (*stubRows) Close() error             { return nil }
func (r *stubRows) HasNextResultSet() bool { return len(r.statements) > 0 }

func (r *stubRows) NextResultSet() error {
	if len(r.statements) == 0 {
		return io.EOF
	}
	var err error
	r.columns, r.rows, err = r.stub.Answer(r.statements[0])
	r.statements = r.statements[1:]
	return err
}

func (r *stubRows) Next(dest []sqldriver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	copy(dest, r.rows[0])
	r.rows = r.rows[1:]
	return nil
}
