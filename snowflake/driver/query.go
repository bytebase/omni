package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/snowflakedb/gosnowflake/v2"

	"github.com/bytebase/omni/driver"
	snowflakeanalysis "github.com/bytebase/omni/snowflake/analysis"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// Session opens one client connection, held until Close, so session state such
// as the current schema and a temporary table persists across Query calls.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &session{conn: conn}, nil
}

type session struct {
	conn *sql.Conn
}

var _ driver.StreamSession = (*session)(nil)

func (s *session) Close() error {
	discardConn(s.conn)
	return nil
}

// discardConn closes conn and drops its physical connection rather than
// returning it to the pool. A Snowflake session carries the database, schema,
// role, warehouse and transaction state its statements set, and the next
// borrower of the same connection would inherit them: a script that ran USE
// DATABASE would decide where another caller's unqualified write lands.
func discardConn(conn *sql.Conn) {
	// database/sql closes the physical connection when Raw's function reports
	// that the connection is unusable.
	_ = conn.Raw(func(any) error { return sqldriver.ErrBadConn })
	_ = conn.Close()
}

// Query runs each statement of script in order on the session's connection,
// setting the current schema before each one so that a schema set for this call
// does not follow the session into the next. Errors are the client's and the
// server's: gosnowflake's *gosnowflake.SnowflakeError for a statement Snowflake
// refused.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs script as Query does and streams its rows into stream
// without materializing Result.Rows. The client downloads a result in chunks
// and holds the ones it has fetched ahead of the reader, which resultParams
// bounds.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	segments, err := snowflakeanalysis.Engine.Split(script)
	if err != nil {
		return err
	}
	var statements []string
	for _, statement := range segments {
		if statement.Empty {
			continue
		}
		statements = append(statements, statement.Text)
	}
	if len(statements) == 0 {
		return nil
	}

	type preparedStatement struct {
		text        string
		returnsData bool
	}
	prepared := make([]preparedStatement, 0, len(statements))
	for _, statement := range statements {
		if opts.Explain {
			explained, err := snowflakeanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		} else if opts.Limit > 0 {
			if rewritten, err := snowflakeanalysis.RewriteResultLimit(statement, opts.Limit); err == nil {
				statement = rewritten
			} else {
				// The newline ends a trailing line comment inside the wrapper,
				// which would otherwise swallow the closing parenthesis.
				statement = fmt.Sprintf("SELECT * FROM (%s\n) LIMIT %d", trimStatement(statement), opts.Limit)
			}
		}
		returns, err := classify(statement, opts.MaskingEnabled)
		if err != nil {
			return err
		}
		prepared = append(prepared, preparedStatement{text: statement, returnsData: returns})
	}

	for stmtIdx, statement := range prepared {
		if opts.Schema != "" {
			if _, err := s.conn.ExecContext(ctx, "USE SCHEMA "+quoteIdent(opts.Schema)); err != nil {
				return err
			}
		} else {
			// A session whose earlier statement ran USE DATABASE would otherwise
			// decide where this call's unqualified names resolve. PUBLIC may not
			// exist in the database, and there is nothing to do about it here.
			_, _ = s.conn.ExecContext(ctx, "USE SCHEMA PUBLIC")
		}
		header := driver.ResultHeader{StatementIndex: stmtIdx, Statement: statement.text}
		failed, err := s.streamStatement(ctx, header, statement.returnsData, opts, stream)
		if err != nil {
			return err
		}
		if failed {
			break
		}
	}
	return nil
}

// classify reports whether the session runs statement as a query rather than as
// a command reporting affected rows. The decision is snowflake/analysis's; this
// function holds the wiring to it.
//
// A statement omni cannot parse runs as a query, as Bytebase ran it: the answer
// is a hint about how to send a statement, and the server decides whether the
// statement is valid. A caller that masks columns by tracing them through the
// statement gets the parse error instead, because a statement the analysis
// could not read is one whose answer it could not withhold rows from.
//
// A procedure call is a query when masking is off: CALL returns a value or a
// table, which the analysis counts as a statement that returns nothing.
func classify(statement string, maskingEnabled bool) (bool, error) {
	_, returns, err := snowflakeanalysis.Engine.ValidateQuery(statement)
	if err != nil {
		if maskingEnabled {
			return false, err
		}
		return true, nil
	}
	if returns || maskingEnabled {
		return returns, nil
	}
	return returnsFromProcedure(statement), nil
}

// returnsFromProcedure reports whether statement calls a procedure and returns
// data: a CALL, which a WITH can precede, a query that holds one, or a result
// pipe with one anywhere in it, which returns what its last statement does.
func returnsFromProcedure(statement string) bool {
	file, err := parser.Parse(statement)
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	last := file.Stmts[0]
	if pipe, ok := last.(*ast.ResultScanStmt); ok {
		last = pipe.Query
	}
	switch last.(type) {
	case *ast.CallStmt, *ast.SelectStmt, *ast.SetOperationStmt, *ast.QueryExpr,
		*ast.ShowStmt, *ast.DescribeStmt, *ast.ListStmt, *ast.ExplainStmt:
	default:
		return false
	}
	calls := false
	ast.Inspect(file.Stmts[0], func(n ast.Node) bool {
		if _, ok := n.(*ast.CallStmt); ok {
			calls = true
		}
		return !calls
	})
	return calls
}

// statementContext returns ctx with the client's one-statement limit lifted. A
// scripting block (BEGIN ... END) is one statement to the splitter and several to
// the wire, and the client refuses more than one per request unless told to
// allow them, which is what Bytebase's driver asked for too.
func statementContext(ctx context.Context) context.Context {
	return gosnowflake.WithMultiStatement(ctx, 0)
}

// trimStatement trims a statement's surrounding whitespace and its trailing
// semicolons, so it can be wrapped in a subquery.
func trimStatement(statement string) string {
	return strings.TrimLeftFunc(strings.TrimRightFunc(statement, isSpaceOrSemicolon), unicode.IsSpace)
}

// isSpaceOrSemicolon reports whether r ends a statement without being part of
// one.
func isSpaceOrSemicolon(r rune) bool {
	return unicode.IsSpace(r) || r == ';'
}

// streamStatement runs the statement header names, as a query when it returns
// rows and as a command otherwise. It reports whether the statement failed,
// which ends the script; the error is the stream's own.
func (s *session) streamStatement(ctx context.Context, header driver.ResultHeader, returnsData bool, opts driver.QueryOptions, stream driver.ResultStream) (failed bool, streamErr error) {
	startTime := time.Now()
	end := func(end driver.ResultEnd) (bool, error) {
		end.Latency = time.Since(startTime)
		end.Plan = statementPlan(header.Statement, end, opts)
		return end.Err != nil, stream.OnResultEnd(end)
	}
	if returnsData {
		return s.streamQuery(ctx, header, opts, stream, end)
	}

	sqlResult, err := s.conn.ExecContext(statementContext(ctx), header.Statement)
	if cbErr := stream.OnResultStart(header); cbErr != nil {
		return false, cbErr
	}
	if err != nil {
		return end(driver.ResultEnd{Err: err})
	}
	affectedRows, err := sqlResult.RowsAffected()
	if err != nil {
		// RowsAffected is only meaningful for DML, and the editor cannot tell
		// it from DDL here.
		affectedRows = 0
	}
	return end(driver.ResultEnd{AffectedRows: &affectedRows})
}

// streamQuery runs a statement that returns rows and reports its end through
// end. A callback that fails cancels the statement before the cursor closes, so
// the client downloads no chunk after it.
func (s *session) streamQuery(ctx context.Context, header driver.ResultHeader, opts driver.QueryOptions, stream driver.ResultStream, end func(driver.ResultEnd) (bool, error)) (failed bool, streamErr error) {
	startFailed := func(err error) (bool, error) {
		if cbErr := stream.OnResultStart(header); cbErr != nil {
			return false, cbErr
		}
		return end(driver.ResultEnd{Err: err})
	}

	stmtCtx, cancelStmt := context.WithCancel(statementContext(ctx))
	defer cancelStmt()
	rows, err := s.conn.QueryContext(stmtCtx, header.Statement)
	if err != nil {
		return startFailed(err)
	}
	defer rows.Close()
	defer func() {
		if streamErr != nil {
			cancelStmt()
		}
	}()

	columns, metas, err := readColumns(rows)
	if err != nil {
		return startFailed(err)
	}
	header.Columns = columns
	if err := stream.OnResultStart(header); err != nil {
		return false, err
	}
	truncated, err, cbErr := streamRows(rows, columns, metas, opts.MaxResultBytes, stream)
	if cbErr != nil {
		return false, cbErr
	}
	return end(driver.ResultEnd{Truncated: truncated, Err: err})
}

// statementPlan is the plan a statement answered with: the one the statement's
// own text asks for, or the one an explain request wrapped it to ask.
func statementPlan(statement string, end driver.ResultEnd, opts driver.QueryOptions) *driver.Plan {
	var plan *driver.Plan
	if format, executed, ok := snowflakeanalysis.DescribeExplain(statement); ok {
		plan = &driver.Plan{Format: format, Executed: executed}
	}
	if opts.Explain {
		format := driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())
		plan = driver.ExplainPlan(&driver.Result{Err: end.Err, Truncated: end.Truncated, Plan: plan}, format)
	}
	return plan
}

// readColumns reads a result set's columns and what the conversions need of
// each.
func readColumns(rows *sql.Rows) ([]driver.Column, []columnMeta, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	metas := make([]columnMeta, len(columnTypes))
	for i, columnType := range columnTypes {
		metas[i] = newColumnMeta(columnType)
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(metas[i].typeName),
		}
	}
	return columns, metas, nil
}

// streamRows decodes rows into stream, stopping at maxResultBytes when that is
// positive. stmtErr is the statement's error and streamErr a callback's.
func streamRows(rows *sql.Rows, columns []driver.Column, metas []columnMeta, maxResultBytes int64, stream driver.ResultStream) (truncated bool, stmtErr, streamErr error) {
	if len(columns) == 0 {
		return false, nil, nil
	}
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	// One destination for every column: the client answers a column's value as
	// the Go type its own type map picks, and the conversion below reads that
	// type together with the column's type name.
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	for !truncated && rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return false, err, nil
		}
		row := batcher.NextRow()
		for i := range columns {
			row[i] = convertValue(metas[i], values[i])
		}
		var err error
		if truncated, err = batcher.Commit(); err != nil {
			return false, nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return false, err, nil
	}
	return truncated, nil, batcher.Flush()
}

// columnMeta is what the conversions read off a result column besides its name:
// the client's type name, and the exactness the client states for a numeric or
// temporal column.
//
// It is a value rather than the *sql.ColumnType it came from so that a
// conversion can be tested without a result set, which a package with no
// account cannot make.
type columnMeta struct {
	// typeName is the client's own name for the column's type: FIXED, REAL,
	// TEXT, DATE, TIME, TIMESTAMP_NTZ, TIMESTAMP_LTZ, TIMESTAMP_TZ, VARIANT,
	// OBJECT, ARRAY, BINARY, BOOLEAN or DECFLOAT.
	typeName string
	// precision and scale are what the client reports for the type. For a FIXED
	// column they are the declared precision and scale; for a TIME column the
	// fractional-second digits arrive as the precision; for a TIMESTAMP column
	// the client reports neither.
	precision, scale int32
	hasPrecision     bool
}

// newColumnMeta reads meta from a result column.
func newColumnMeta(columnType *sql.ColumnType) columnMeta {
	precision, scale, ok := columnType.DecimalSize()
	return columnMeta{
		typeName:     columnType.DatabaseTypeName(),
		precision:    int32(precision),
		scale:        int32(scale),
		hasPrecision: ok,
	}
}

// fractionalDigits is the number of fractional-second digits a TIME or
// TIMESTAMP column declares. The client states a TIME column's as its
// precision, and none for a TIMESTAMP column, which Snowflake defaults to 9.
func (m columnMeta) fractionalDigits() int32 {
	if m.typeName == "TIME" && m.hasPrecision {
		return m.precision
	}
	return 9
}

// convertValue maps one scanned cell to the contract's Value.
//
// The client answers a column as the Go type its type map picks: a string for a
// FIXED, REAL, TEXT, VARIANT, OBJECT, ARRAY, DECFLOAT or BOOLEAN value (unless
// the caller asked for higher-precision or structured types), a time.Time for a
// DATE, TIME or TIMESTAMP, and []byte for a BINARY. A FIXED value keeps its
// exact digits as text when it declares a scale, as a decimal column does in
// trino's and SQL Server's drivers.
func convertValue(meta columnMeta, value any) driver.Value {
	switch raw := value.(type) {
	case nil:
		return driver.Value{Kind: driver.Null}
	case int64:
		return driver.Value{Kind: driver.Int64, Int64: raw}
	case float64:
		return driver.Value{Kind: driver.Float64, Float64: raw}
	case bool:
		return driver.Value{Kind: driver.Bool, Bool: raw}
	case []byte:
		return driver.Value{Kind: driver.Bytes, Bytes: raw}
	case time.Time:
		return convertTime(meta, raw)
	case string:
		return convertText(meta, raw)
	default:
		// A value kind this driver does not know — a structured OBJECT or ARRAY
		// a caller asked the client to build — is reported as its text rather
		// than dropped.
		return driver.Value{Kind: driver.String, String: fmt.Sprint(raw)}
	}
}

// convertText maps a value the client stated as text.
func convertText(meta columnMeta, text string) driver.Value {
	switch meta.typeName {
	case "FIXED":
		// A FIXED with a scale is a decimal, and its digits are exact only as
		// text.
		if meta.scale == 0 {
			if number, err := strconv.ParseInt(text, 10, 64); err == nil {
				return driver.Value{Kind: driver.Int64, Int64: number}
			}
		}
	case "REAL":
		if number, err := strconv.ParseFloat(text, 64); err == nil {
			return driver.Value{Kind: driver.Float64, Float64: number}
		}
	case "BOOLEAN":
		if boolean, err := strconv.ParseBool(text); err == nil {
			return driver.Value{Kind: driver.Bool, Bool: boolean}
		}
	}
	return driver.Value{Kind: driver.String, String: text}
}

// convertTime maps a value the client stated as an instant or a wall clock.
func convertTime(meta columnMeta, value time.Time) driver.Value {
	switch meta.typeName {
	case "DATE":
		return driver.Value{Kind: driver.String, String: value.Format(time.DateOnly)}
	case "TIME":
		return driver.Value{Kind: driver.String, String: formatClock(value, meta.fractionalDigits())}
	case "TIMESTAMP_NTZ":
		// A wall clock, which the client states in UTC fields.
		if !driver.TimestampInRange(value) {
			return driver.Value{Kind: driver.String, String: value.UTC().Format("2006-01-02 15:04:05.999999999")}
		}
		return driver.Value{Kind: driver.Timestamp, Time: value, Precision: meta.fractionalDigits()}
	case "TIMESTAMP_LTZ", "TIMESTAMP_TZ":
		// An instant: the client renders LTZ in the session's zone and keeps
		// TZ's own offset.
		if !driver.TimestampInRange(value) {
			return driver.Value{Kind: driver.String, String: value.Format(time.RFC3339Nano)}
		}
		return driver.Value{Kind: driver.TimestampTZ, Time: value, Precision: meta.fractionalDigits()}
	default:
		return driver.Value{Kind: driver.String, String: value.Format(time.RFC3339Nano)}
	}
}

// formatClock writes a TIME value, whose own date is a stand-in, with digits
// fractional-second digits.
func formatClock(value time.Time, digits int32) string {
	clock := value.Format("15:04:05")
	if digits <= 0 {
		return clock
	}
	nanoseconds := fmt.Sprintf("%09d", value.Nanosecond())
	if digits > int32(len(nanoseconds)) {
		digits = int32(len(nanoseconds))
	}
	return clock + "." + nanoseconds[:digits]
}
