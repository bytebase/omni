package testcontainer

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
)

// Parser is the pin row of the account that judges compat.tsv.
const Parser = "parser"

// JudgeParallel is how many statements a recording asks the account about at
// once, each on a session of its own.
const JudgeParallel = 32

// Judge returns the function that asks the pinned account whether it takes a
// statement's syntax (compat.SnowflakeVerdict, which runs no statement). It
// logs in as SNOWFLAKE_DSN does, but as the role PUBLIC alone, with no
// warehouse and no database, so a statement that did run could reach nothing.
// The function is safe for concurrent use.
func Judge(t testing.TB, pin enginetest.Pin) func(sql string) (string, error) {
	t.Helper()
	config := account(t)
	config.Database, config.Schema, config.Warehouse, config.Role = "", "", "", "PUBLIC"
	db := sql.OpenDB(publicOnly{gosnowflake.NewConnector(gosnowflake.SnowflakeDriver{}, *config)})
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(JudgeParallel)
	db.SetMaxIdleConns(JudgeParallel)
	checkRelease(t, db, pin)
	return func(statement string) (string, error) {
		return compat.SnowflakeVerdict(statement, func(sql string) (int, string, error) {
			_, err := db.ExecContext(context.Background(), sql)
			var se *gosnowflake.SnowflakeError
			switch {
			case err == nil:
				return 0, "", nil
			case errors.As(err, &se):
				return se.Number, se.Message, nil
			}
			return 0, "", err
		})
	}
}

// publicOnly opens sessions that hold no role but their primary one.
type publicOnly struct{ driver.Connector }

func (c publicOnly) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := conn.(driver.ExecerContext).ExecContext(ctx, "USE SECONDARY ROLES NONE", nil); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return conn, nil
}
