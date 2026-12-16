package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	hiveanalysis "github.com/bytebase/omni/hive/analysis"
)

// Session opens one server connection held until Close, so a database USE
// selects stays selected for the next Query.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	if err := d.selectDatabase(ctx, conn); err != nil {
		discard(conn)
		return nil, err
	}
	return &session{conn: conn}, nil
}

// discard closes conn rather than return it to the pool: gohive never reports a
// connection broken, and nothing resets what a session's statements set on it.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return sqldriver.ErrBadConn })
}

// selectDatabase starts conn from the database this driver was opened on, or
// from Hive's default when none was named. The pool has no reset hook for Hive,
// so a connection an Execute script left on its own database arrives still there.
func (d *Driver) selectDatabase(ctx context.Context, conn *sql.Conn) error {
	name := d.databaseName
	if name == "" {
		name = "default"
	}
	if _, err := conn.ExecContext(ctx, "USE "+quoteBacktick(name)); err != nil {
		return fmt.Errorf("failed to select database %s: %w", name, err)
	}
	return nil
}

var (
	_ driver.Session        = (*session)(nil)
	_ driver.StreamSession  = (*session)(nil)
	_ driver.SessionChecker = (*session)(nil)
)

type session struct {
	conn *sql.Conn
}

func (s *session) Close() error {
	discard(s.conn)
	return nil
}

// Usable reports whether the connection still answers after a Query in which
// something failed, since a statement's error does not say whether the
// connection broke.
func (s *session) Usable(ctx context.Context, results []*driver.Result, err error) bool {
	if err == nil && (len(results) == 0 || results[len(results)-1].Err == nil) {
		return true
	}
	_, pingErr := s.conn.ExecContext(ctx, "SELECT 1")
	return pingErr == nil
}

// Query runs each statement of script in order on the session's connection.
//
// Every statement runs as a query, as Bytebase ran it: Hive answers a
// statement that returns rows with a result set and any other with an
// operation that has none, and reading that operation's rows is where Hive's
// error arrives, as the statement's Result.Err. Change scripts go through
// Execute instead.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	commands, err := splitCommands(script)
	if err != nil {
		return fmt.Errorf("failed to split statements: %w", err)
	}
	if len(commands) == 0 {
		return nil
	}
	// Select the database the caller names every time: a statement of the
	// script may select another one, and its USE is a statement like any other.
	if opts.Schema != "" {
		if _, err := s.conn.ExecContext(ctx, "USE "+quoteBacktick(opts.Schema)); err != nil {
			return fmt.Errorf("failed to select database %s: %w", opts.Schema, err)
		}
	}

	var explainFormat analysis.ExplainFormat
	if opts.Explain {
		explainFormat = driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())
	}

	for stmtIdx, command := range commands {
		statement := hiveanalysis.TrimStatement(command.Text)
		if opts.Explain {
			explained, err := hiveanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		}
		planFormat, isPlan := hiveanalysis.PlanFormat(statement)
		limit := opts.Limit
		if isPlan {
			limit = 0
		}
		start := time.Now()
		stop, err := streamQueryRows(ctx, s.conn, stmtIdx, statement, opts.MaxResultBytes, limit, isPlan, planFormat, opts.Explain, explainFormat, stream, start)
		if err != nil {
			return err
		}
		if stop {
			break
		}
	}
	return nil
}

// queryStatement runs one statement on the driver's pool, for the sync.
func (d *Driver) queryStatement(ctx context.Context, statement string, maxResultBytes int64) (*driver.Result, error) {
	collector := &singleResultCollector{}
	if _, err := streamQueryRows(ctx, d.db, 0, statement, maxResultBytes, 0, false, "", false, analysis.ExplainFormatDefault, collector, time.Now()); err != nil {
		return nil, err
	}
	if collector.result == nil {
		return &driver.Result{Statement: statement}, nil
	}
	if collector.result.Err != nil {
		return nil, collector.result.Err
	}
	return collector.result, nil
}

// queryer runs a statement: the driver's pool, or one session's connection.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type singleResultCollector struct {
	result *driver.Result
}

func (c *singleResultCollector) OnResultStart(header driver.ResultHeader) error {
	c.result = &driver.Result{
		Statement: header.Statement,
		Columns:   header.Columns,
	}
	return nil
}

func (c *singleResultCollector) OnRows(rows [][]driver.Value) error {
	for _, row := range rows {
		c.result.Rows = append(c.result.Rows, slices.Clone(row))
	}
	return nil
}

func (c *singleResultCollector) OnResultEnd(end driver.ResultEnd) error {
	if end.Err != nil {
		c.result.Columns = nil
		c.result.Rows = nil
	}
	c.result.Truncated = end.Truncated
	c.result.Err = end.Err
	c.result.Latency = end.Latency
	c.result.Plan = end.Plan
	return nil
}

// streamQueryRows runs one statement and streams its rows, stopping at limit
// rows or once the rows pass maxResultBytes; 0 is no cap for either.
func streamQueryRows(
	ctx context.Context,
	q queryer,
	stmtIdx int,
	statement string,
	maxResultBytes int64,
	limit int,
	isPlan bool,
	planFormat string,
	explain bool,
	explainFormat analysis.ExplainFormat,
	stream driver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	stmtCtx, cancelStmt := context.WithCancel(ctx)
	defer cancelStmt()

	rows, err := q.QueryContext(stmtCtx, statement)
	if err != nil {
		return emitStatementError(stmtIdx, statement, fmt.Errorf("failed to execute query: %w", err), startTime, stream)
	}
	defer rows.Close()

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		_ = rows.Close()
		return emitStatementError(stmtIdx, statement, fmt.Errorf("failed to get column types: %w", err), startTime, stream)
	}
	columns := make([]driver.Column, len(columnTypes))
	for i, col := range columnTypes {
		columns[i] = driver.Column{Name: col.Name(), TypeName: strings.ToUpper(col.DatabaseTypeName())}
	}

	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
		Columns:        columns,
	}); cbErr != nil {
		cancelStmt()
		_ = rows.Close()
		return false, cbErr
	}

	truncated, stmtErr, cbErr := streamRows(rows, columns, maxResultBytes, limit, stream)
	if cbErr != nil {
		cancelStmt()
		_ = rows.Close()
		return false, cbErr
	}
	if stmtErr != nil {
		_ = rows.Close()
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     stmtErr,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	_ = rows.Close()

	var plan *driver.Plan
	if isPlan {
		plan = &driver.Plan{Format: planFormat}
	}
	if explain {
		plan = driver.ExplainPlan(&driver.Result{Truncated: truncated, Plan: plan}, explainFormat)
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Truncated: truncated,
		Latency:   time.Since(startTime),
		Plan:      plan,
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

func emitStatementError(stmtIdx int, statement string, stmtErr error, startTime time.Time, stream driver.ResultStream) (bool, error) {
	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
	}); cbErr != nil {
		return false, cbErr
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Err:     stmtErr,
		Latency: time.Since(startTime),
	}); cbErr != nil {
		return false, cbErr
	}
	return true, nil
}

func streamRows(
	rows *sql.Rows,
	columns []driver.Column,
	maxResultBytes int64,
	limit int,
	stream driver.ResultStream,
) (truncated bool, stmtErr error, streamErr error) {
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	values := make([]any, len(columns))
	valuePtrs := make([]any, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	rowCount := 0
	for rows.Next() {
		clear(values)
		if err := rows.Scan(valuePtrs...); err != nil {
			return batcher.Truncated(), fmt.Errorf("failed to scan row: %w", err), nil
		}
		row := batcher.NextRow()
		for i, col := range columns {
			row[i] = parseValueType(values[i], col.TypeName)
		}
		rowCount++
		trunc, err := batcher.Commit()
		if err != nil {
			return batcher.Truncated(), nil, err
		}
		if trunc || (limit > 0 && rowCount >= limit) {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return batcher.Truncated(), fmt.Errorf("error iterating rows: %w", err), nil
	}
	if err := batcher.Flush(); err != nil {
		return batcher.Truncated(), nil, err
	}
	return batcher.Truncated(), nil, nil
}

// parseValueType maps one cell gohive decoded onto the contract's kinds.
// A float column becomes text with twenty fractional digits, as Bytebase
// mapped it; the driver's own DOUBLE and FLOAT values are the follow-up fix.
func parseValueType(value any, typeName string) driver.Value {
	if value == nil {
		return driver.Value{Kind: driver.Null}
	}

	switch typeName {
	case "BOOLEAN_TYPE", "BOOLEAN":
		if b, ok := value.(bool); ok {
			return driver.Value{Kind: driver.Bool, Bool: b}
		}
	case "TINYINT_TYPE", "TINYINT", "SMALLINT_TYPE", "SMALLINT", "INT_TYPE", "INT":
		if i, ok := value.(int64); ok {
			return driver.Value{Kind: driver.Int32, Int64: int64(int32(i))}
		}
	case "BIGINT_TYPE", "BIGINT":
		if i, ok := value.(int64); ok {
			return driver.Value{Kind: driver.Int64, Int64: i}
		}
	case "DOUBLE_TYPE", "DOUBLE":
		if f, ok := value.(float64); ok {
			return driver.Value{Kind: driver.Float64, Float64: f}
		}
	case "FLOAT_TYPE", "FLOAT":
		if f, ok := value.(float64); ok {
			// FLOAT is four bytes on the server; gohive decodes every number as a
			// float64, so narrow it to the value Hive stored.
			return driver.Value{Kind: driver.Float32, Float64: float64(float32(f))}
		}
	case "BINARY_TYPE", "BINARY":
		if b, ok := value.([]byte); ok {
			return driver.Value{Kind: driver.Bytes, Bytes: b}
		}
	}

	// Every other type arrives as the Go value its cell holds, and a string
	// is what a caller reads: gohive decodes a string column as a string.
	switch v := value.(type) {
	case []byte:
		return driver.Value{Kind: driver.String, String: string(v)}
	case string:
		return driver.Value{Kind: driver.String, String: v}
	case int64:
		return driver.Value{Kind: driver.String, String: strconv.FormatInt(v, 10)}
	case float64:
		return driver.Value{Kind: driver.String, String: strconv.FormatFloat(v, 'f', -1, 64)}
	case bool:
		return driver.Value{Kind: driver.String, String: strconv.FormatBool(v)}
	default:
		return driver.Value{Kind: driver.String, String: fmt.Sprintf("%v", v)}
	}
}

func quoteBacktick(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }
