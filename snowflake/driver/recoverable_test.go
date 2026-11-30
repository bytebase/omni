package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"

	snowflakeparser "github.com/bytebase/omni/snowflake/parser"
)

type rawError string

func (e rawError) Error() string { return string(e) }

func TestIsRecoverableQueryError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{err: nil, want: true},
		{err: rawError("002043 (02000): SQL compilation error:\nObject does not exist, or operation cannot be performed."), want: true},
		{err: rawError("003001 (42501): SQL access control error:\nInsufficient privileges to operate on schema 'SECRET'."), want: true},
		{err: rawError("390201 (-1): Object does not exist, or operation cannot be performed."), want: true},
		{err: rawError("002003: no SQL state"), want: true},
		{err: &snowflakeparser.ParseError{Message: "syntax error"}, want: true},
		{err: fmt.Errorf("wrapped: %w", &snowflakeparser.ParseError{Message: "syntax error"}), want: true},
		{err: rawError("EXPLAIN plans a single statement"), want: true},
		{err: rawError("EXPLAIN needs a statement to plan"), want: true},
		{err: &gosnowflake.SnowflakeError{Number: 2003, SQLState: "42S02", Message: "Object 'T' does not exist"}, want: true},
		{err: &gosnowflake.SnowflakeError{Number: 2003, SQLState: "42S02", QueryID: "01b2", IncludeQueryID: true, Message: "Object 'T' does not exist"}, want: true},
		{err: fmt.Errorf("USE SCHEMA: %w", &gosnowflake.SnowflakeError{Number: 2043, SQLState: "02000", Message: "missing"}), want: true},
		{err: errors.Join(errors.New("first"), rawError("002043 (02000): missing")), want: true},

		{err: errors.New("connection lost"), want: false},
		{err: rawError("000604 (57014): SQL execution canceled"), want: false},
		{err: rawError("261000 (08006): failed to POST. HTTP: 503"), want: false},
		{err: rawError("390111 (-1): Session no longer exists. New login required to access the service."), want: false},
		{err: rawError("390112 (-1): Your session has expired. Please login again."), want: false},
		{err: &gosnowflake.SnowflakeError{Number: 390112, Message: "Your session has expired."}, want: false},
		{err: rawError("000000 (22000): zero code"), want: false},
		{err: rawError("002043 (0123456789): state too long"), want: false},
		{err: rawError("002043 x"), want: false},
		{err: sql.ErrConnDone, want: false},
		{err: sqldriver.ErrBadConn, want: false},
		{err: context.Canceled, want: false},
		{err: fmt.Errorf("query: %w", context.DeadlineExceeded), want: false},
	} {
		if got := IsRecoverableQueryError(context.Background(), tc.err); got != tc.want {
			t.Errorf("IsRecoverableQueryError(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if IsRecoverableQueryError(ctx, rawError("002043 (02000): SQL compilation error")) {
		t.Error("an error under a canceled context must not keep the session")
	}
}
