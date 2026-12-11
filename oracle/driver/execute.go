package driver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	omnidriver "github.com/bytebase/omni/driver"
	oracleparser "github.com/bytebase/omni/oracle/parser"
)

// Execute runs each statement of script under opts.Transaction and returns the
// rows they affected in total, reporting each step to opts.Log as it goes.
// Oracle has no CREATE DATABASE, so opts.CreateDatabase is refused. SQL*Plus
// commands in the script are skipped. opts.Isolation applies to Transactional
// mode, which refuses READ UNCOMMITTED and REPEATABLE READ because Oracle offers
// only READ COMMITTED and SERIALIZABLE; AutoCommit ignores it.
func (d *Driver) Execute(ctx context.Context, script string, opts omnidriver.ExecuteOptions) (int64, error) {
	if opts.CreateDatabase {
		return 0, errors.New("create database is not supported for Oracle")
	}
	// Splitting alone is enough: a statement the parser does not know still runs,
	// as it does in SQL*Plus.
	var commands []omnidriver.Command
	for _, statement := range oracleparser.Split(script) {
		if statement.Empty() || statement.Kind == oracleparser.SegmentSQLPlusCommand {
			continue
		}
		commands = append(commands, omnidriver.Command{
			Text:      statement.Text,
			ByteStart: statement.ByteStart,
			ByteEnd:   statement.ByteEnd,
		})
	}
	if len(commands) == 0 {
		return 0, nil
	}

	conn, err := d.db.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get connection: %w", err)
	}
	defer func() { _ = conn.Close() }()

	if opts.Transaction == omnidriver.AutoCommit {
		return executeInAutoCommitMode(ctx, conn, commands, opts.Log)
	}
	setIsolation, err := setTransactionIsolation(opts.Isolation)
	if err != nil {
		return 0, err
	}
	return executeInTransactionMode(ctx, conn, commands, opts.Log, setIsolation)
}

// executeInTransactionMode runs the script in one transaction.
// setIsolation, when not empty, is the transaction's first statement: go-ora's
// BeginTx refuses any level but the default.
func executeInTransactionMode(ctx context.Context, conn *sql.Conn, commands []omnidriver.Command, log omnidriver.ExecuteLogger, setIsolation string) (int64, error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		logTransactionControl(log, omnidriver.Begin, err)
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	if setIsolation != "" {
		if _, err := tx.ExecContext(ctx, setIsolation); err != nil {
			_ = tx.Rollback()
			logTransactionControl(log, omnidriver.Begin, err)
			return 0, fmt.Errorf("failed to begin transaction: %w", err)
		}
	}
	logTransactionControl(log, omnidriver.Begin, nil)

	committed := false
	defer func() {
		if committed {
			return
		}
		rollbackErr := tx.Rollback()
		logTransactionControl(log, omnidriver.Rollback, rollbackErr)
	}()

	var totalAffected int64
	for _, command := range commands {
		logCommandExecute(log, command)
		sqlResult, err := tx.ExecContext(ctx, command.Text)
		if err != nil {
			logCommandResponse(log, 0, nil, err)
			return 0, err
		}
		affected := affectedRows(sqlResult)
		logCommandResponse(log, affected, []int64{affected}, nil)
		totalAffected += affected
	}

	if err := tx.Commit(); err != nil {
		logTransactionControl(log, omnidriver.Commit, err)
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}
	logTransactionControl(log, omnidriver.Commit, nil)
	committed = true
	return totalAffected, nil
}

// executeInAutoCommitMode runs each statement on its own, stopping at the first
// failure.
func executeInAutoCommitMode(ctx context.Context, conn *sql.Conn, commands []omnidriver.Command, log omnidriver.ExecuteLogger) (int64, error) {
	var totalAffected int64
	for _, command := range commands {
		logCommandExecute(log, command)
		sqlResult, err := conn.ExecContext(ctx, command.Text)
		if err != nil {
			logCommandResponse(log, 0, nil, err)
			return totalAffected, err
		}
		affected := affectedRows(sqlResult)
		logCommandResponse(log, affected, []int64{affected}, nil)
		totalAffected += affected
	}
	return totalAffected, nil
}

// affectedRows reads a statement's affected rows, which a DDL statement does not
// report.
func affectedRows(result sql.Result) int64 {
	affected, err := result.RowsAffected()
	if err != nil {
		return 0
	}
	return affected
}

// setTransactionIsolation is the statement that sets level, or empty for the
// server's default.
func setTransactionIsolation(level omnidriver.IsolationLevel) (string, error) {
	switch level {
	case "":
		return "", nil
	case omnidriver.ReadCommitted, omnidriver.Serializable:
		return "SET TRANSACTION ISOLATION LEVEL " + string(level), nil
	default:
		return "", fmt.Errorf("invalid isolation level for Oracle: %s. Supported levels: READ COMMITTED, SERIALIZABLE", level)
	}
}

func logCommandExecute(log omnidriver.ExecuteLogger, command omnidriver.Command) {
	if log != nil {
		log.CommandExecute(command)
	}
}

func logCommandResponse(log omnidriver.ExecuteLogger, affected int64, perResult []int64, err error) {
	if log != nil {
		log.CommandResponse(affected, perResult, err)
	}
}

func logTransactionControl(log omnidriver.ExecuteLogger, op omnidriver.TransactionOp, err error) {
	if log != nil {
		log.TransactionControl(op, err)
	}
}

// withoutSQLPlusCommands blanks the SQL*Plus commands of a script, which
// Oracle does not execute over a session. They are blanked rather than removed,
// so every other statement keeps its byte offsets, and their line breaks stay,
// so a / before one is still alone on its line.
func withoutSQLPlusCommands(script string) string {
	blanked := []byte(script)
	for _, segment := range oracleparser.Split(script) {
		if segment.Kind != oracleparser.SegmentSQLPlusCommand {
			continue
		}
		for i := segment.ByteStart; i < segment.ByteEnd; i++ {
			if blanked[i] != '\r' && blanked[i] != '\n' {
				blanked[i] = ' '
			}
		}
	}
	return string(blanked)
}
