package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"strconv"
	"strings"

	"github.com/bytebase/omni/driver"
	snowflakeparser "github.com/bytebase/omni/snowflake/parser"
)

// Usable reports whether the session is still healthy after a Query. A failed
// statement's error is on its Result and leaves the session as it was.
func (*session) Usable(ctx context.Context, _ []*driver.Result, err error) bool {
	return isRecoverableQueryError(ctx, err)
}

// isRecoverableQueryError reports whether err, returned by Session.Query,
// left the session healthy, so later calls on it keep temporary tables and
// open transactions. Session.Query returns an error of its own only on the
// parse and explain checks before it touches the connection, and on USE
// SCHEMA when QueryOptions.Schema is set.
func isRecoverableQueryError(ctx context.Context, err error) bool {
	if err == nil {
		return true
	}
	if ctx.Err() != nil ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, sqldriver.ErrBadConn) {
		return false
	}
	var parseErr *snowflakeparser.ParseError
	if errors.As(err, &parseErr) {
		return true
	}
	switch err.Error() {
	case "EXPLAIN needs a statement to plan", "EXPLAIN plans a single statement":
		return true
	default:
	}
	return isRecoverableServerError(err)
}

func isRecoverableServerError(err error) bool {
	queue := []error{err}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == nil {
			continue
		}
		if code, sqlState, ok := parseErrorPrefix(cur.Error()); ok {
			if strings.HasPrefix(sqlState, "08") || strings.HasPrefix(sqlState, "57") {
				return false
			}
			// Snowflake server SQL compilation, execution and access-control codes
			// sit below gosnowflake's 260000+ client and network range; 390201 is
			// the object-not-found or unauthorized code, while 390111, 390112 and
			// 3903xx mean a closed or expired session or token.
			return (code > 0 && code < 260000) || code == 390201
		}
		switch u := cur.(type) {
		case interface{ Unwrap() error }:
			queue = append(queue, u.Unwrap())
		case interface{ Unwrap() []error }:
			queue = append(queue, u.Unwrap()...)
		default:
		}
	}
	return false
}

// parseErrorPrefix parses the "%06d (%s): ..." or "%06d: ..." prefix of a
// gosnowflake error message, which any error wrapping one may repeat.
func parseErrorPrefix(msg string) (int, string, bool) {
	if len(msg) < 8 {
		return 0, "", false
	}
	for i := range 6 {
		if msg[i] < '0' || msg[i] > '9' {
			return 0, "", false
		}
	}
	code, err := strconv.Atoi(msg[:6])
	if err != nil {
		return 0, "", false
	}
	rest := msg[6:]
	if strings.HasPrefix(rest, " (") {
		end := strings.Index(rest[2:], "): ")
		if end <= 0 || end > 8 {
			return 0, "", false
		}
		return code, rest[2 : 2+end], true
	}
	if strings.HasPrefix(rest, ": ") {
		return code, "", true
	}
	return 0, "", false
}
