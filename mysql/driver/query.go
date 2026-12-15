package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	mysqlanalysis "github.com/bytebase/omni/mysql/analysis"
	"github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// Session opens one server connection held until Close so session variables
// and temporary tables persist across Query calls. The connection's default
// database is the driver's, which is why QueryOptions.Schema is ignored: the
// caller selects a schema for its own analysis, and a statement that means
// another database names it. The session starts lexing as omni does even
// when the server's default sql_mode differs: see keepOmniLexing.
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
	if _, err := s.keepOmniLexing(ctx); err != nil {
		discardConn(conn)
		return nil, err
	}
	return s, nil
}

type session struct {
	driver *Driver
	conn   *sql.Conn
	connID uint64
}

// Close discards the physical connection: see discardConn.
func (s *session) Close() error {
	discardConn(s.conn)
	return nil
}

// discardConn closes conn's physical connection instead of returning it to the
// pool. MySQL's session state outlives a statement — the default database,
// session variables, temporary tables, an open transaction — and
// go-sql-driver's ResetSession only checks that the connection is alive, so a
// pooled connection would hand that state to the next caller. Returning
// ErrBadConn from Raw makes database/sql close it, and marks the Conn used up,
// so no further call is needed.
func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return sqldriver.ErrBadConn })
}

// lexicalModes are the sql_mode flags under which MySQL reads a statement's
// text differently from omni: ANSI_QUOTES makes "x" a name, and
// NO_BACKSLASH_ESCAPES makes a backslash in a string a plain character. ANSI
// turns ANSI_QUOTES on again whenever the mode is set.
var lexicalModes = []string{"ANSI_QUOTES", "NO_BACKSLASH_ESCAPES", "ANSI"}

// backslashCharsets are the character sets in which a backslash byte can end a
// multibyte character. With one of them as character_set_client, a backslash
// after such a lead byte in the UTF-8 text a caller sends escapes nothing.
var backslashCharsets = []string{"big5", "cp932", "gb18030", "gbk", "sjis"}

var errLexing = errors.New("a query session cannot turn on ANSI_QUOTES or NO_BACKSLASH_ESCAPES in sql_mode, or set character_set_client to a character set in which a backslash can end a character, because its statements are split and analyzed without them; the session was set back")

// keepOmniLexing turns lexicalModes off in the session's sql_mode, keeping its
// other flags, sets a backslashCharsets character_set_client back to utf8mb4,
// and reports whether it changed either. Every statement is split, rewritten
// and analyzed as UTF-8 in the default lexical mode, and otherwise text the
// analysis reads as a string can be a column the server returns.
func (s *session) keepOmniLexing(ctx context.Context) (bool, error) {
	var mode, charset string
	if err := s.conn.QueryRowContext(ctx, "SELECT @@SESSION.sql_mode, @@SESSION.character_set_client").Scan(&mode, &charset); err != nil {
		return false, err
	}
	var sets []string
	modes := strings.Split(mode, ",")
	kept := slices.DeleteFunc(slices.Clone(modes), func(m string) bool {
		return slices.Contains(lexicalModes, strings.ToUpper(strings.TrimSpace(m)))
	})
	if len(kept) != len(modes) {
		sets = append(sets, "SESSION sql_mode = '"+strings.Join(kept, ",")+"'")
	}
	if slices.Contains(backslashCharsets, strings.ToLower(charset)) {
		sets = append(sets, "SESSION character_set_client = utf8mb4")
	}
	if len(sets) == 0 {
		return false, nil
	}
	_, err := s.conn.ExecContext(ctx, "SET "+strings.Join(sets, ", "))
	return true, err
}

// Query runs each non-empty statement of script in order on the session's
// connection. Errors returned by MySQL unwrap to *mysql.MySQLError. A script
// the parser cannot read is the call's error and no statement of it runs:
// every statement is parsed before the first is sent.
//
// Masking is the caller's work: every row here comes from a statement whose
// columns its analysis traces, so QueryOptions.MaskingEnabled changes nothing.
//
// A statement that may change how the server lexes and leaves it lexing
// otherwise than omni fails with errLexing once the session is set back, and
// the script stops: see keepOmniLexing.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each non-empty statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	rawStmts := splitCommands(script)
	if len(rawStmts) == 0 {
		return nil
	}

	type preparedStmt struct {
		text        string
		returnsData bool
		// checkLexing is a statement that may change how the server lexes the
		// next one: see mayChangeLexing.
		checkLexing bool
	}
	prepared := make([]preparedStmt, 0, len(rawStmts))
	for _, cmd := range rawStmts {
		parsed, err := parseStatement(script, cmd)
		if err != nil {
			return err
		}
		// An executable comment holding no statement, as in /*! */, parses to
		// nothing: there is no statement to run. A command that parses to
		// several statements, as one statement terminator inside a DELIMITER
		// block does, is refused: the connection would send them together and
		// only the first one's result would come back.
		if len(parsed.Items) == 0 {
			continue
		}
		if len(parsed.Items) > 1 {
			return fmt.Errorf("a command must hold one statement, but %q holds %d", strings.TrimSpace(cmd.Text), len(parsed.Items))
		}
		node := parsed.Items[0]
		readOnly, returnsData := mysqlanalysis.ValidateQuery(parsed.Items)
		checkLexing := !(readOnly && returnsData) && mayChangeLexing(node)

		statement := cmd.Text
		if opts.Explain {
			explained, err := mysqlanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
			// An explain request answers with a plan, or with the description
			// of a table that EXPLAIN names.
			returnsData = true
		} else if opts.Limit > 0 {
			statement = mysqlanalysis.StatementWithResultLimit(statement, opts.Limit)
		}

		// A statement the read-only whitelist does not name may still answer
		// with rows, and masking withholds the rows of a statement whose
		// columns the caller's analysis cannot trace.
		if serverReturnsRows(node) {
			returnsData = !opts.MaskingEnabled
		}
		prepared = append(prepared, preparedStmt{text: statement, returnsData: returnsData, checkLexing: checkLexing})
	}

	// A plain EXPLAIN follows the session's explain_format from 8.0.32, so
	// only the JSON asked for outright has a format to name.
	explainFormat := analysis.ExplainFormatDefault
	if opts.Explain && opts.ExplainFormat == analysis.ExplainFormatJSON {
		explainFormat = analysis.ExplainFormatJSON
	}

	for stmtIdx, stmt := range prepared {
		startTime := time.Now()
		res := s.streamStatement(ctx, stmtIdx, stmt.text, stmt.returnsData, opts.MaxResultBytes, stream)
		if res.streamErr != nil {
			if !res.aborted {
				s.killOnCancel(ctx, res.streamErr)
			}
			if stmt.checkLexing {
				_, _ = s.keepOmniLexing(ctx)
			}
			return res.streamErr
		}
		err := res.stmtErr
		if err != nil && !res.aborted {
			s.driver.killQueryOnCancel(err, s.connID)
		}
		if stmt.checkLexing {
			// A failed statement keeps its own error, but the check still runs.
			setBack, checkErr := s.keepOmniLexing(ctx)
			if checkErr != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				s.driver.killQueryOnCancel(checkErr, s.connID)
			}
			if err == nil {
				err = checkErr
				if err == nil && setBack {
					err = errLexing
				}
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
		plan := res.plan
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

// mayChangeLexing reports whether node may change the session's sql_mode or
// character_set_client. A DML or DDL statement does not, since a stored
// program it runs restores both when it returns, and a check after one would
// reset the ROW_COUNT(), FOUND_ROWS() and warnings the caller may read next.
func mayChangeLexing(node ast.Node) bool {
	t := mysqlanalysis.StatementTypeOf(node)
	return t == analysis.StatementTypeUnspecified || t == analysis.Execute
}

// serverReturnsRows reports whether the server answers node with a result set
// that mysql/analysis's read-only whitelist does not name: a stored procedure's
// result sets, a table check's diagnosis, and a handler's read. It is what the
// pinned servers answer with columns; DO, SET, FLUSH, a cache load without a
// cache, and every write answer none.
func serverReturnsRows(node ast.Node) bool {
	switch node.(type) {
	case *ast.CallStmt, *ast.CheckTableStmt, *ast.ChecksumTableStmt,
		*ast.AnalyzeTableStmt, *ast.OptimizeTableStmt, *ast.RepairTableStmt,
		*ast.LoadIndexIntoCacheStmt, *ast.HandlerReadStmt:
		return true
	}
	return false
}

// parseStatement parses the statement at cmd, reporting a parse error at the
// script's coordinates so a caller locates it in the text it supplied.
func parseStatement(script string, cmd driver.Command) (*ast.List, error) {
	parsed, err := mysqlparser.Parse(cmd.Text)
	if err != nil {
		return nil, scriptParseError(script, cmd.ByteStart, err)
	}
	return parsed, nil
}

// scriptParseError moves a statement's parse error onto the script the
// statement came from. A segment parsed on its own reports positions relative
// to itself, and a caller holds the script.
func scriptParseError(script string, offset int, err error) error {
	var parseErr *mysqlparser.ParseError
	if offset == 0 || !errors.As(err, &parseErr) {
		return err
	}
	moved := *parseErr
	moved.Position += offset
	if moved.Position < 0 || moved.Position > len(script) {
		return &moved
	}
	moved.Line = 1 + strings.Count(script[:moved.Position], "\n")
	lineStart := strings.LastIndexByte(script[:moved.Position], '\n') + 1
	lineEnd := strings.IndexByte(script[moved.Position:], '\n')
	if lineEnd < 0 {
		lineEnd = len(script)
	} else {
		lineEnd += moved.Position
	}
	moved.Column = utf8.RuneCountInString(script[lineStart:moved.Position]) + 1
	moved.RelatedText = script[lineStart:lineEnd]
	return &moved
}

type statementOutcome struct {
	started      bool
	aborted      bool
	affectedRows *int64
	truncated    bool
	plan         *driver.Plan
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
		// Only the first result set is the statement's result. The rest are
		// drained rather than closed, because a later set can carry the
		// statement's error, as a procedure that selects and then signals does.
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
		var plan *driver.Plan
		if format, executed, ok := mysqlanalysis.DescribeExplain(statement); ok {
			plan = &driver.Plan{
				Format:   strings.ToUpper(format),
				Executed: executed,
			}
		}
		return statementOutcome{
			started:   true,
			truncated: batcher.Truncated(),
			plan:      plan,
		}
	}

	// A statement that returns no rows carries the application comment too, so
	// that a write from the query editor is attributable to the caller in the
	// server's log as a query is. Bytebase's MySQL driver sends it bare.
	sqlResult, err := s.conn.ExecContext(ctx, s.driver.withAppComment(statement))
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
	case "FLOAT", "DOUBLE", "FLOAT4", "FLOAT8":
		return new(sql.NullFloat64)
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT", "INT2", "INT4", "INT8":
		return new(sql.NullInt64)
	case "UNSIGNED TINYINT", "UNSIGNED SMALLINT", "UNSIGNED MEDIUMINT", "UNSIGNED INT", "UNSIGNED BIGINT":
		return new(sql.Null[uint64])
	case "BIT", "VARBIT", "BINARY", "VARBINARY", "BLOB", "TINYBLOB", "MEDIUMBLOB", "LONGBLOB", "GEOMETRY":
		return new([]byte)
	default:
		return new(sql.NullString)
	}
}

func convertValue(typeName string, columnType *sql.ColumnType, value any) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			_, scale, _ := columnType.DecimalSize()
			if typeName == "TIMESTAMP" || typeName == "DATETIME" {
				return parseTimestampOrStringValue(raw.String, int32(scale))
			}
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *sql.Null[uint64]:
		if raw.Valid {
			return driver.Value{Kind: driver.Uint64, Uint64: raw.V}
		}
	case *[]byte:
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
	var t time.Time
	var err error
	switch {
	case strings.Contains(raw, "T"):
		// A caller that sets the client's parseTime parameter is handed a
		// time.Time, which database/sql renders as RFC 3339 into the string
		// the column scans into.
		t, err = time.Parse(time.RFC3339Nano, raw)
	case strings.Contains(raw, "."):
		t, err = time.Parse("2006-01-02 15:04:05.999999999", raw)
	default:
		t, err = time.Parse(time.DateTime, raw)
	}
	if err != nil || t.Year() < 1 || t.Year() > 9999 {
		return driver.Value{Kind: driver.String, String: raw}
	}
	// The contract's Timestamp is a wall clock in UTC fields, so the calendar
	// fields are rebuilt there rather than converted: a client that renders a
	// value in another zone, as parseTime with loc does, then reports the same
	// wall clock and the same instant everywhere.
	t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	return driver.Value{Kind: driver.Timestamp, Time: t, Precision: scale}
}
