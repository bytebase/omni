package driver

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/bytebase/omni/doris/analysis"
	"github.com/bytebase/omni/doris/parser"
	"github.com/bytebase/omni/driver"
)

// splitCommands splits script into the statements a query request runs, in
// order, each with the text and byte range the task log reports.
func splitCommands(script string) []driver.Command {
	segments := parser.Split(script)
	commands := make([]driver.Command, 0, len(segments))
	for _, seg := range segments {
		if seg.Empty() {
			continue
		}
		end := seg.ByteEnd
		if end < len(script) && script[end] == ';' {
			end++
		}
		commands = append(commands, driver.Command{
			Text:      script[seg.ByteStart:end],
			ByteStart: seg.ByteStart,
			ByteEnd:   end,
		})
	}
	return commands
}

// Session opens one server connection held until Close so session variables
// and temporary tables persist across Query calls. The session starts with
// NO_BACKSLASH_ESCAPES off even when the server's default sql_mode has it.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	connID, err := d.readConnectionID(ctx, conn)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	s := &session{driver: d, conn: conn, connID: connID}
	if _, err := s.keepBackslashEscapes(ctx); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

type session struct {
	driver *Driver
	conn   *sql.Conn
	connID uint64
}

var _ driver.StreamSession = (*session)(nil)

func (s *session) Close() error {
	return s.conn.Close()
}

var errNoBackslashEscapes = errors.New("a query session cannot set NO_BACKSLASH_ESCAPES, because its statements are split and analyzed with a backslash as an escape; the mode was turned off again")

// keepBackslashEscapes turns NO_BACKSLASH_ESCAPES off in the session's sql_mode
// and reports whether it was on. Doris reads a backslash in a string as an
// escape only without that mode, and every statement is split, rewritten and
// analyzed that way. Under it, text the analysis reads as part of a string can
// be a column the server returns.
func (s *session) keepBackslashEscapes(ctx context.Context) (bool, error) {
	var mode string
	if err := s.conn.QueryRowContext(ctx, "SELECT @@SESSION.sql_mode").Scan(&mode); err != nil {
		return false, err
	}
	modes := strings.Split(mode, ",")
	kept := slices.DeleteFunc(slices.Clone(modes), func(m string) bool {
		return strings.EqualFold(strings.TrimSpace(m), "NO_BACKSLASH_ESCAPES")
	})
	if len(kept) == len(modes) {
		return false, nil
	}
	_, err := s.conn.ExecContext(ctx, "SET SESSION sql_mode = '"+strings.Join(kept, ",")+"'")
	return true, err
}

// Query runs each non-empty statement of script in order on the session's
// connection. Errors returned by Doris unwrap to *mysql.MySQLError. An
// explain request the rewriter cannot read is the call's error; a statement
// the parser cannot read still runs, as a query, and the server's answer
// decides.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each non-empty statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	commands := splitCommands(script)
	if len(commands) == 0 {
		return nil
	}

	// Rewrite every statement before running any, so a rewrite that fails
	// leaves no statement results behind.
	type preparedStatement struct {
		text        string
		returnsData bool
		// read is a statement omni parsed as one that returns rows, which
		// leaves the session's sql_mode as it was.
		read bool
	}
	prepared := make([]preparedStatement, 0, len(commands))
	for _, cmd := range commands {
		statement := cmd.Text
		if opts.Explain {
			explained, err := analysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		} else if opts.Limit > 0 {
			statement = analysis.RewriteResultLimit(statement, opts.Limit)
		}

		_, returnsData, err := analysis.Engine.ValidateQuery(statement)
		read := err == nil && returnsData
		if err != nil {
			// A statement omni cannot parse runs as a query, as Bytebase runs
			// it, and the server's answer decides.
			returnsData = true
		}
		prepared = append(prepared, preparedStatement{text: statement, returnsData: returnsData, read: read})
	}

	explainFormat := driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())

	for stmtIdx, stmt := range prepared {
		startTime := time.Now()
		res := s.streamStatement(ctx, stmtIdx, stmt.text, stmt.returnsData, opts.MaxResultBytes, stream)
		if res.streamErr != nil {
			if !res.aborted {
				s.killOnCancel(ctx, res.streamErr)
			}
			if !stmt.read {
				_, _ = s.keepBackslashEscapes(ctx)
			}
			return res.streamErr
		}
		err := res.stmtErr
		if err != nil && !res.aborted {
			s.driver.killQueryOnCancel(err, s.connID)
		}
		if err == nil && !stmt.read {
			var turnedOff bool
			if turnedOff, err = s.keepBackslashEscapes(ctx); err != nil {
				s.driver.killQueryOnCancel(err, s.connID)
			} else if turnedOff {
				err = errNoBackslashEscapes
			}
		}
		if !res.started {
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: stmtIdx,
				Statement:      stmt.text,
			}); cbErr != nil {
				s.killOnCancel(ctx, cbErr)
				return cbErr
			}
		}
		if err != nil {
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     err,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				s.killOnCancel(ctx, cbErr)
				return cbErr
			}
			break
		}
		var plan *driver.Plan
		if format, executed, ok := analysis.DescribeExplain(stmt.text); ok {
			plan = &driver.Plan{Format: format, Executed: executed}
		}
		if opts.Explain {
			plan = driver.ExplainPlan(&driver.Result{Truncated: res.truncated, Plan: plan}, explainFormat)
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			AffectedRows: res.affectedRows,
			Truncated:    res.truncated,
			Latency:      time.Since(startTime),
			Plan:         plan,
		}); cbErr != nil {
			s.killOnCancel(ctx, cbErr)
			return cbErr
		}
	}
	return nil
}

func (s *session) killOnCancel(ctx context.Context, err error) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		s.driver.killQueryOnCancel(err, s.connID)
		return
	}
	s.driver.killQueryOnCancel(ctx.Err(), s.connID)
}

type statementOutcome struct {
	started      bool
	aborted      bool
	affectedRows *int64
	truncated    bool
	stmtErr      error
	streamErr    error
}

func (s *session) streamStatement(
	ctx context.Context,
	stmtIdx int,
	statement string,
	returnsData bool,
	maxResultBytes int64,
	stream driver.ResultStream,
) statementOutcome {
	if returnsData {
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		defer cancelStmt()
		rows, err := s.conn.QueryContext(stmtCtx, s.driver.withAppComment(statement))
		if err != nil {
			return statementOutcome{stmtErr: err}
		}
		rowsClosed := false
		closeRows := func() {
			if !rowsClosed {
				rowsClosed = true
				_ = rows.Close()
			}
		}
		abortRows := func() {
			if !rowsClosed {
				rowsClosed = true
				if !s.driver.killQuery(s.connID) {
					cancelStmt()
				}
				_ = rows.Close()
			}
		}
		defer closeRows()

		closeOnErr := func(err error) bool {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				abortRows()
				return true
			}
			closeRows()
			return false
		}

		columnNames, err := rows.Columns()
		if err != nil {
			return statementOutcome{aborted: closeOnErr(err), stmtErr: err}
		}
		columnTypes, err := rows.ColumnTypes()
		if err != nil {
			return statementOutcome{aborted: closeOnErr(err), stmtErr: err}
		}
		columns := make([]driver.Column, len(columnNames))
		for i, ct := range columnTypes {
			columns[i] = driver.Column{
				Name:     columnNames[i],
				TypeName: strings.ToUpper(ct.DatabaseTypeName()),
			}
		}
		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
			Columns:        columns,
		}); cbErr != nil {
			abortRows()
			return statementOutcome{aborted: true, streamErr: cbErr}
		}

		batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
		if len(columns) > 0 {
			dest := make([]any, len(columns))
			for i, col := range columns {
				dest[i] = makeValueByTypeName(col.TypeName)
			}
			for rows.Next() {
				// Clear *[]byte destinations before reusing dest so database/sql
				// never appends into a previous row's slice.
				for _, d := range dest {
					if raw, ok := d.(*[]byte); ok {
						*raw = nil
					}
				}
				if err := rows.Scan(dest...); err != nil {
					return statementOutcome{started: true, aborted: closeOnErr(err), truncated: batcher.Truncated(), stmtErr: err}
				}
				row := batcher.NextRow()
				for i, col := range columns {
					row[i] = convertValue(col.TypeName, columnTypes[i], dest[i])
				}
				trunc, cbErr := batcher.Commit()
				if cbErr != nil {
					abortRows()
					return statementOutcome{started: true, aborted: true, truncated: batcher.Truncated(), streamErr: cbErr}
				}
				if trunc {
					break
				}
			}
		}
		if err := rows.Err(); err != nil {
			return statementOutcome{started: true, aborted: closeOnErr(err), truncated: batcher.Truncated(), stmtErr: err}
		}
		for rows.NextResultSet() {
			for rows.Next() {
			}
		}
		if err := rows.Err(); err != nil {
			return statementOutcome{started: true, aborted: closeOnErr(err), truncated: batcher.Truncated(), stmtErr: err}
		}
		closeRows()
		if cbErr := batcher.Flush(); cbErr != nil {
			return statementOutcome{started: true, truncated: batcher.Truncated(), streamErr: cbErr}
		}
		return statementOutcome{
			started:   true,
			truncated: batcher.Truncated(),
		}
	}

	sqlResult, err := s.conn.ExecContext(ctx, statement)
	if err != nil {
		return statementOutcome{stmtErr: err}
	}
	affectedRows, err := sqlResult.RowsAffected()
	if err != nil {
		affectedRows = 0
	}
	return statementOutcome{affectedRows: &affectedRows}
}

func makeValueByTypeName(typeName string) any {
	switch typeName {
	case "VARCHAR", "TEXT", "UUID", "DATETIME", "TIMESTAMP":
		return new(sql.NullString)
	case "BOOL":
		return new(sql.NullBool)
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT", "INT2", "INT4", "INT8":
		return new(sql.NullInt64)
	case "FLOAT", "DOUBLE", "FLOAT4", "FLOAT8":
		return new(sql.NullFloat64)
	case "BIT", "VARBIT":
		return new([]byte)
	default:
		return new(sql.NullString)
	}
}

func convertValue(typeName string, columnType *sql.ColumnType, value any) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			if typeName == "TIMESTAMP" || typeName == "DATETIME" {
				_, scale, _ := columnType.DecimalSize()
				return parseTimestampOrStringValue(raw.String, int32(scale))
			}
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *[]byte:
		// nil is SQL NULL; an empty non-nil slice is a zero-byte value.
		if *raw != nil {
			return driver.Value{Kind: driver.Bytes, Bytes: *raw}
		}
	case *sql.NullBool:
		if raw.Valid {
			return driver.Value{Kind: driver.Bool, Bool: raw.Bool}
		}
	case *sql.NullFloat64:
		if raw.Valid {
			return driver.Value{Kind: driver.Float64, Float64: raw.Float64}
		}
	}
	return driver.Value{Kind: driver.Null}
}

func parseTimestampOrStringValue(raw string, scale int32) driver.Value {
	var (
		t   time.Time
		err error
	)
	if strings.Contains(raw, ".") {
		t, err = time.Parse("2006-01-02 15:04:05.999999999", raw)
	} else {
		t, err = time.Parse(time.DateTime, raw)
	}
	if err != nil || t.Year() < 1 || t.Year() > 9999 {
		return driver.Value{Kind: driver.String, String: raw}
	}
	return driver.Value{Kind: driver.Timestamp, Time: t, Precision: scale}
}
