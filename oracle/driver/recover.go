package driver

import (
	"context"
	sqldriver "database/sql/driver"
	"fmt"

	goora "github.com/sijms/go-ora/v2"
)

// clientConn is what database/sql reads of a go-ora connection.
type clientConn interface {
	sqldriver.Conn
	sqldriver.ConnPrepareContext
	sqldriver.ConnBeginTx
	sqldriver.ExecerContext
	sqldriver.QueryerContext
	sqldriver.Pinger
	sqldriver.SessionResetter
	sqldriver.NamedValueChecker
}

// clientRows is what database/sql reads of a go-ora result.
type clientRows interface {
	sqldriver.Rows
	sqldriver.RowsNextResultSet
	sqldriver.RowsColumnTypeDatabaseTypeName
	sqldriver.RowsColumnTypeLength
	sqldriver.RowsColumnTypeNullable
	sqldriver.RowsColumnTypePrecisionScale
	sqldriver.RowsColumnTypeScanType
}

var (
	_ clientConn = (*goora.Connection)(nil)
	_ clientRows = (*goora.DataSet)(nil)
)

// recoveringConn returns a go-ora panic while reading an answer as the query's
// error. go-ora panics on any value of a user-defined object type, whose type
// this driver never registers, and a panic inside database/sql leaves the
// connection locked, so closing it would hang. The panic leaves the answer
// half read, so the connection refuses further use and the pool drops it.
type recoveringConn struct {
	clientConn
	broken bool
}

func (c *recoveringConn) QueryContext(ctx context.Context, query string, args []sqldriver.NamedValue) (rows sqldriver.Rows, err error) {
	if c.broken {
		return nil, sqldriver.ErrBadConn
	}
	defer c.recoverAsError(&err)
	rows, err = c.clientConn.QueryContext(ctx, query, args)
	if r, ok := rows.(clientRows); ok {
		return &recoveringRows{clientRows: r, conn: c}, err
	}
	return rows, err
}

func (c *recoveringConn) ExecContext(ctx context.Context, query string, args []sqldriver.NamedValue) (sqldriver.Result, error) {
	if c.broken {
		return nil, sqldriver.ErrBadConn
	}
	return c.clientConn.ExecContext(ctx, query, args)
}

// IsValid lets database/sql drop the connection as it returns to the pool.
func (c *recoveringConn) IsValid() bool { return !c.broken }

func (c *recoveringConn) recoverAsError(err *error) {
	if r := recover(); r != nil {
		c.broken = true
		*err = fmt.Errorf("the Oracle client cannot decode this result: %v", r)
	}
}

// recoveringRows recovers a panic in a later fetch, which go-ora decodes as
// Next reaches it.
type recoveringRows struct {
	clientRows
	conn *recoveringConn
}

func (r *recoveringRows) Next(dest []sqldriver.Value) (err error) {
	defer r.conn.recoverAsError(&err)
	return r.clientRows.Next(dest)
}
