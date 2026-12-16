package driver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	mssqlanalysis "github.com/bytebase/omni/mssql/analysis"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

var _ driver.StreamSession = (*session)(nil)

var (
	errBatchMismatch = errors.New("cannot match the batch's result sets to its statements; a procedure call that returns rows must be the only statement in its batch that does, so separate the others with GO")
	// The sentence is Bytebase's own, shown to the user as it stands.
	errWithheldRows = errors.New("Rows returned by a procedure call or an OUTPUT clause are hidden because data masking can't be applied to them.") //nolint:staticcheck // the text is the message Bytebase shows
)

// stmtType says what a statement of a batch returns.
type stmtType = int

const (
	stmtTypeUnknown stmtType = 1 << iota
	// stmtTypeResultSetGenerating returns exactly one result set.
	stmtTypeResultSetGenerating
	stmtTypeRowCountGenerating
	// stmtTypeProcedure returns any number of result sets and row counts.
	stmtTypeProcedure
	// stmtTypeOutput is a data modification whose OUTPUT clause returns rows.
	stmtTypeOutput
	// stmtTypeUntraced is a statement whose rows masking cannot trace to columns:
	// a procedure call, a RECEIVE or a READTEXT.
	stmtTypeUntraced
)

// Session opens one server connection held until Close, so what a statement
// sets (a session option, a temporary table) holds for the next.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &session{driver: d, conn: conn}, nil
}

type session struct {
	driver *Driver
	conn   *sql.Conn
}

func (s *session) Close() error { return s.conn.Close() }

// Query runs the script's batches in order and returns one result per
// statement. A statement that fails ends the script: its Result carries the
// error, and the error returned is nil. Errors wrapping SQL Server's own
// unwrap to gomssqldb.Error, whose text the driver unpacks to every message
// the server sent. A batch the parser cannot read, a statement it can read
// but not classify (control flow), or a multi-statement batch that fails on
// the server is the call's error, with the results of the batches before it.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	c := &mssqlQueryCollector{lastPrimaryIdx: -1}
	err := s.QueryStream(ctx, script, opts, c)
	return c.finish(), err
}

// QueryStream runs the script's batches in order and streams each statement's
// results into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	nextStmtIdx := 0
	batch := mssqlanalysis.NewBatcher(script)
	for {
		command, err := batch.Next()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return fmt.Errorf("failed to get next batch for statement: %s: %w", batch.Batch().Text, err)
			}
			if v := batch.Batch(); v != nil && v.Text != "" {
				stop, err := s.queryBatch(ctx, v.Text, opts, &nextStmtIdx, stream)
				if err != nil {
					return err
				}
				if stop {
					return nil
				}
			}
			break
		}
		if command == nil {
			continue
		}
		goCommand, ok := command.(*mssqlanalysis.GoCommand)
		if !ok {
			return fmt.Errorf("unsupported command type: %T", command)
		}
		v := batch.Batch()
		for i := uint(0); i < goCommand.Count; i++ {
			stop, err := s.queryBatch(ctx, v.Text, opts, &nextStmtIdx, stream)
			if err != nil {
				return err
			}
			if stop {
				return nil
			}
		}
		batch.Reset()
	}
	return nil
}

type mssqlQueryCollector struct {
	results              []*driver.Result
	extra                []*driver.Result
	current              *driver.Result
	stmtIdx              int
	lastPrimaryIdx       int
	lastPrimaryExtraMark int
}

func (c *mssqlQueryCollector) OnResultStart(header driver.ResultHeader) error {
	c.stmtIdx = header.StatementIndex
	if header.StatementIndex != driver.ExtraResultStatement {
		c.lastPrimaryIdx = len(c.results)
		c.lastPrimaryExtraMark = len(c.extra)
	}
	c.current = &driver.Result{
		Statement: header.Statement,
		Columns:   header.Columns,
	}
	return nil
}

func (c *mssqlQueryCollector) OnRows(rows [][]driver.Value) error {
	if c.current == nil {
		return nil
	}
	for _, row := range rows {
		c.current.Rows = append(c.current.Rows, slices.Clone(row))
	}
	return nil
}

func (c *mssqlQueryCollector) OnResultEnd(end driver.ResultEnd) error {
	if c.current == nil {
		return nil
	}
	failed := end.Err != nil && !errors.Is(end.Err, errWithheldRows)
	// A statement that fails on an additional result set collapses to a single
	// failed statement result with no extra results, matching Session.Query.
	if c.stmtIdx == driver.ExtraResultStatement && failed {
		if c.lastPrimaryIdx >= 0 && c.lastPrimaryIdx < len(c.results) {
			c.results[c.lastPrimaryIdx] = &driver.Result{
				Statement: c.results[c.lastPrimaryIdx].Statement,
				Err:       end.Err,
				Latency:   end.Latency,
			}
		}
		c.extra = c.extra[:c.lastPrimaryExtraMark]
		c.current = nil
		return nil
	}
	if failed {
		c.current.Columns = nil
		c.current.Rows = nil
	}
	c.current.AffectedRows = end.AffectedRows
	c.current.Truncated = end.Truncated
	c.current.Err = end.Err
	c.current.Latency = end.Latency
	c.current.Messages = end.Messages
	c.current.Plan = end.Plan
	if c.stmtIdx == driver.ExtraResultStatement {
		c.extra = append(c.extra, c.current)
	} else {
		c.results = append(c.results, c.current)
	}
	c.current = nil
	return nil
}

func (c *mssqlQueryCollector) finish() []*driver.Result {
	if len(c.results) == 0 && len(c.extra) == 0 {
		return nil
	}
	return append(c.results, c.extra...)
}

// batchStatement is one statement of a batch.
type batchStatement struct {
	text string
	node ast.Node
}

// queryBatch runs one batch and streams one result per statement, plus any
// additional result sets a statement returns (with ExtraResultStatement).
// stop reports that a statement failed, which ends the script; err reports
// that the batch could not be split or classified, or that a stream callback
// failed.
func (s *session) queryBatch(ctx context.Context, batch string, opts driver.QueryOptions, nextStmtIdx *int, stream driver.ResultStream) (bool, error) {
	list, err := parser.Parse(batch)
	if err != nil {
		return true, err
	}
	if len(list.Items) == 0 {
		return false, nil
	}
	statements := make([]batchStatement, len(list.Items))
	for i, segment := range parser.StatementSegments(batch, list) {
		statements[i] = batchStatement{text: segment.Text, node: list.Items[i]}
	}

	if opts.Explain {
		return s.explainBatch(ctx, statements, opts, nextStmtIdx, stream)
	}
	return s.runBatch(ctx, statements, opts, nextStmtIdx, stream)
}

// explainBatch runs each statement under the session's plan output and streams
// the plan as the statement's result.
func (s *session) explainBatch(ctx context.Context, statements []batchStatement, opts driver.QueryOptions, nextStmtIdx *int, stream driver.ResultStream) (bool, error) {
	showplan := showplanStatistic(opts.ExplainFormat)
	if _, err := s.conn.ExecContext(ctx, "SET "+showplan+" ON"); err != nil {
		return true, fmt.Errorf("failed to enable explain mode: %w", err)
	}
	defer func() {
		// A cancelled context cannot send the option; the session is dropped with it.
		_, _ = s.conn.ExecContext(context.WithoutCancel(ctx), "SET "+showplan+" OFF")
	}()

	for _, statement := range statements {
		idx := *nextStmtIdx
		*nextStmtIdx++
		start := time.Now()
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		rows, err := s.conn.QueryContext(stmtCtx, statement.text)
		if err != nil {
			cancelStmt()
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: idx,
				Statement:      statement.text,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     err,
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}

		columns, columnTypes, err := readColumns(rows)
		if err != nil {
			_ = rows.Close()
			cancelStmt()
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: idx,
				Statement:      statement.text,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     err,
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: idx,
			Statement:      statement.text,
			Columns:        columns,
		}); cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			return false, cbErr
		}
		truncated, stmtErr, cbErr := streamRows(rows, columns, columnTypes, opts.MaxResultBytes, 0, false, stream)
		if cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			return false, cbErr
		}
		_ = rows.Close()
		cancelStmt()
		if stmtErr != nil {
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     stmtErr,
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Truncated: truncated,
			Latency:   time.Since(start),
			Plan:      &driver.Plan{Format: showplanFormat(opts.ExplainFormat)},
		}); cbErr != nil {
			return false, cbErr
		}
	}
	return false, nil
}

// showplanStatistic picks the session option that turns on the requested plan
// output. SQL Server has no JSON showplan, so anything but XML takes the
// tabular plan.
func showplanStatistic(format analysis.ExplainFormat) string {
	if format == analysis.ExplainFormatXML {
		return "SHOWPLAN_XML"
	}
	return "SHOWPLAN_ALL"
}

// showplanFormat names the plan showplanStatistic asks for: SHOWPLAN_XML answers
// one XML document, and SHOWPLAN_ALL a row per operator.
func showplanFormat(format analysis.ExplainFormat) string {
	if format == analysis.ExplainFormatXML {
		return "XML"
	}
	return "TEXT"
}

// runBatch runs the batch and returns one result per statement: a statement
// that returns rows yields the result set the server returned for it, and a
// statement that reports only a count yields that count.
//
// A batch of more than one statement is sent as one request, so what SQL Server
// scopes to a batch (a DECLARE'd variable, a table variable) holds across its
// statements. It reports such a batch's affected rows only through the
// *sqlexp.ReturnMessage message loop, whose MsgRowsAffected values are
// interleaved with MsgNext and MsgNextResultSet; a tape cannot carry the message
// object or that order, so only a lone statement's count is read.
func (s *session) runBatch(ctx context.Context, statements []batchStatement, opts driver.QueryOptions, nextStmtIdx *int, stream driver.ResultStream) (bool, error) {
	if len(statements) == 1 {
		return s.runStatementAlone(ctx, statements[0], opts, nextStmtIdx, stream)
	}
	return s.runBatchTogether(ctx, statements, opts, nextStmtIdx, stream)
}

// runStatementAlone runs a lone statement, which reports its own affected rows.
// stop reports that the statement failed to run, which ends the script: a
// result whose rows masking withheld carries an error too, and does not.
func (s *session) runStatementAlone(ctx context.Context, statement batchStatement, opts driver.QueryOptions, nextStmtIdx *int, stream driver.ResultStream) (bool, error) {
	t, err := getStmtType(statement.node)
	if err != nil {
		return true, err
	}
	idx := *nextStmtIdx
	*nextStmtIdx++

	text := statement.text
	if t&(stmtTypeResultSetGenerating|stmtTypeProcedure) != 0 {
		text = withResultLimit(text, opts.Limit)
	}
	start := time.Now()
	switch {
	case t&(stmtTypeResultSetGenerating|stmtTypeProcedure) != 0:
		withheld := opts.MaskingEnabled && t&(stmtTypeProcedure|stmtTypeOutput|stmtTypeUntraced) != 0
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		defer cancelStmt()
		rows, err := s.conn.QueryContext(stmtCtx, text)
		if err != nil {
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: idx,
				Statement:      text,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     unpackMSSQLError(err),
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		defer rows.Close()

		for setNum := 0; ; setNum++ {
			resultStmtIdx := idx
			if setNum > 0 {
				// Additional result sets (from a procedure call or a query under
				// SET STATISTICS XML ON) carry ExtraResultStatement so primary
				// StatementIndex stays 1:1 with statements.
				resultStmtIdx = driver.ExtraResultStatement
			}
			columns, columnTypes, err := readColumns(rows)
			if err != nil {
				_ = rows.Close()
				if cbErr := stream.OnResultStart(driver.ResultHeader{
					StatementIndex: resultStmtIdx,
					Statement:      text,
				}); cbErr != nil {
					return false, cbErr
				}
				if cbErr := stream.OnResultEnd(driver.ResultEnd{
					Err:     unpackMSSQLError(err),
					Latency: time.Since(start),
				}); cbErr != nil {
					return false, cbErr
				}
				return true, nil
			}
			// A non-procedure statement must not emit duplicate results for
			// trailing 0-column result sets.
			if setNum > 0 && t&stmtTypeProcedure == 0 && len(columns) == 0 {
				if rows.NextResultSet() {
					continue
				}
				if err := rows.Err(); err != nil {
					_ = rows.Close()
					if cbErr := stream.OnResultStart(driver.ResultHeader{
						StatementIndex: driver.ExtraResultStatement,
						Statement:      text,
					}); cbErr != nil {
						return false, cbErr
					}
					if cbErr := stream.OnResultEnd(driver.ResultEnd{
						Err:     unpackMSSQLError(err),
						Latency: time.Since(start),
					}); cbErr != nil {
						return false, cbErr
					}
					return true, nil
				}
				_ = rows.Close()
				break
			}
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: resultStmtIdx,
				Statement:      text,
				Columns:        columns,
			}); cbErr != nil {
				cancelStmt()
				_ = rows.Close()
				return false, cbErr
			}
			withholdThis := withheld && len(columns) > 0
			truncated, stmtErr, cbErr := streamRows(rows, columns, columnTypes, opts.MaxResultBytes, opts.Limit, withholdThis, stream)
			if cbErr != nil {
				cancelStmt()
				_ = rows.Close()
				return false, cbErr
			}
			if stmtErr != nil {
				_ = rows.Close()
				if cbErr := stream.OnResultEnd(driver.ResultEnd{
					Err:     unpackMSSQLError(stmtErr),
					Latency: time.Since(start),
				}); cbErr != nil {
					return false, cbErr
				}
				return true, nil
			}
			hasNext := rows.NextResultSet()
			if !hasNext {
				rowsErr := rows.Err()
				_ = rows.Close()
				if rowsErr != nil {
					if cbErr := stream.OnResultEnd(driver.ResultEnd{
						Err:     unpackMSSQLError(rowsErr),
						Latency: time.Since(start),
					}); cbErr != nil {
						return false, cbErr
					}
					return true, nil
				}
			}
			var endErr error
			if withholdThis {
				endErr = errWithheldRows
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Truncated: truncated,
				Err:       endErr,
				Latency:   time.Since(start),
			}); cbErr != nil {
				if hasNext {
					cancelStmt()
					_ = rows.Close()
				}
				return false, cbErr
			}
			if !hasNext {
				break
			}
		}
		return false, nil

	case t&stmtTypeRowCountGenerating != 0:
		sqlResult, err := s.conn.ExecContext(ctx, text)
		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: idx,
			Statement:      text,
		}); cbErr != nil {
			return false, cbErr
		}
		if err != nil {
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     unpackMSSQLError(err),
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		affected, err := sqlResult.RowsAffected()
		if err != nil {
			// A DDL statement reports no count, which the client reports as an error.
			affected = 0
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			AffectedRows: &affected,
			Latency:      time.Since(start),
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil

	default:
		_, err := s.conn.ExecContext(ctx, text)
		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: idx,
			Statement:      text,
		}); cbErr != nil {
			return false, cbErr
		}
		if err != nil {
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     unpackMSSQLError(err),
				Latency: time.Since(start),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			AffectedRows: new(int64),
			Latency:      time.Since(start),
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}
}

// runBatchTogether sends a multi-statement batch in one request, reads every
// result set before emitting, and matches them to statements via matchResults.
// Buffering ensures statements classified stmtTypeUnknown (such as DBCC
// USEROPTIONS or SET STATISTICS XML ON) that emit unexpected result sets fail
// with errBatchMismatch instead of misattributing rows onto a later SELECT.
func (s *session) runBatchTogether(ctx context.Context, statements []batchStatement, opts driver.QueryOptions, nextStmtIdx *int, stream driver.ResultStream) (bool, error) {
	start := time.Now()
	types := make([]stmtType, 0, len(statements))
	texts := make([]string, 0, len(statements))
	batchText := new(strings.Builder)
	for _, statement := range statements {
		t, err := getStmtType(statement.node)
		if err != nil {
			return true, err
		}
		types = append(types, t)
		text := statement.text
		if t&(stmtTypeResultSetGenerating|stmtTypeProcedure) != 0 {
			text = withResultLimit(text, opts.Limit)
		}
		texts = append(texts, text)
		batchText.WriteString(text)
		batchText.WriteString("\n")
	}

	stmtCtx, cancelStmt := context.WithCancel(ctx)
	defer cancelStmt()
	rows, err := s.conn.QueryContext(stmtCtx, batchText.String())
	if err != nil {
		return true, unpackMSSQLError(err)
	}
	defer rows.Close()

	var resultSets []*driver.Result
	for {
		result, err := readRows(rows, opts.MaxResultBytes, opts.Limit)
		if err != nil {
			return true, unpackMSSQLError(err)
		}
		// A statement that reports no rows answers with a columnless result, which
		// belongs to no result set: matching counts only the sets that have columns.
		if len(result.Columns) > 0 {
			resultSets = append(resultSets, result)
		}
		if !rows.NextResultSet() {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return true, unpackMSSQLError(err)
	}
	_ = rows.Close()

	results, extras, err := matchResults(texts, types, resultSets)
	if err != nil {
		return true, err
	}
	latency := time.Since(start)
	for i, matched := range results {
		idx := *nextStmtIdx
		*nextStmtIdx++
		result := matched.result
		if result == nil {
			result = &driver.Result{}
			// A row-count statement's count is unread here, but a statement that
			// reports none affects 0 rows, as it does alone.
			if types[i]&(stmtTypeResultSetGenerating|stmtTypeProcedure|stmtTypeRowCountGenerating) == 0 {
				result.AffectedRows = new(int64)
			}
		}
		// Every statement keeps its text, even one that returned no result set.
		result.Statement = texts[i]
		result.Latency = latency
		if opts.MaskingEnabled && matched.withheld && len(result.Columns) > 0 {
			withholdRows(result)
		}
		if cbErr := replayResult(idx, result, stream); cbErr != nil {
			return false, cbErr
		}
	}
	for _, matched := range extras {
		if opts.MaskingEnabled && matched.withheld && len(matched.result.Columns) > 0 {
			withholdRows(matched.result)
		}
		if cbErr := replayResult(driver.ExtraResultStatement, matched.result, stream); cbErr != nil {
			return false, cbErr
		}
	}
	return false, nil
}

func replayResult(stmtIdx int, res *driver.Result, stream driver.ResultStream) error {
	if err := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      res.Statement,
		Columns:        res.Columns,
	}); err != nil {
		return err
	}
	for start := 0; start < len(res.Rows); start += driver.DefaultStreamBatchRows {
		end := min(start+driver.DefaultStreamBatchRows, len(res.Rows))
		if err := stream.OnRows(res.Rows[start:end]); err != nil {
			return err
		}
	}
	return stream.OnResultEnd(driver.ResultEnd{
		AffectedRows: res.AffectedRows,
		Truncated:    res.Truncated,
		Err:          res.Err,
		Latency:      res.Latency,
		Messages:     res.Messages,
		Plan:         res.Plan,
	})
}

// batchResult pairs a statement's result with whether masking withholds its
// rows.
type batchResult struct {
	result   *driver.Result
	withheld bool
}

// matchResults gives each statement of a batch its result. SQL Server returns
// results in statement order but does not say which statement returned each, so
// a batch whose procedure call returns result sets must have no other statement
// that returns any. The procedure call's result sets after its first are
// returned after every statement's result.
func matchResults(statements []string, types []stmtType, resultSets []*driver.Result) ([]batchResult, []batchResult, error) {
	var withResultSet, procedures int
	for _, t := range types {
		switch {
		case t&stmtTypeResultSetGenerating != 0:
			withResultSet++
		case t&stmtTypeProcedure != 0:
			procedures++
		default:
		}
	}
	procedureReturnedSets := len(resultSets) != withResultSet
	if procedureReturnedSets && (withResultSet > 0 || procedures != 1) {
		return nil, nil, errBatchMismatch
	}

	results := make([]batchResult, len(types))
	var extras []batchResult
	for i, t := range types {
		matched := batchResult{}
		switch {
		case t&stmtTypeResultSetGenerating != 0 && len(resultSets) > 0:
			matched.result, resultSets = resultSets[0], resultSets[1:]
			matched.withheld = t&(stmtTypeOutput|stmtTypeUntraced) != 0
		case t&stmtTypeProcedure != 0 && procedureReturnedSets && len(resultSets) > 0:
			matched.result, resultSets = resultSets[0], resultSets[1:]
			matched.withheld = true
			for _, extra := range resultSets {
				extra.Statement = statements[i]
				extras = append(extras, batchResult{result: extra, withheld: true})
			}
			resultSets = nil
		}
		if matched.result != nil {
			matched.result.Statement = statements[i]
		}
		results[i] = matched
	}
	return results, extras, nil
}

// withResultLimit applies the row limit a query request asks for.
func withResultLimit(text string, limit int) string {
	if limit <= 0 {
		return text
	}
	if limited, err := mssqlanalysis.StatementWithResultLimit(text, limit); err == nil {
		return limited
	}
	return text
}

func readColumns(rows *sql.Rows) ([]driver.Column, []*sql.ColumnType, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	for i, columnType := range columnTypes {
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(columnType.DatabaseTypeName()),
		}
	}
	return columns, columnTypes, nil
}

// streamRows streams one result set into stream, stopping at maxResultBytes,
// and after rowLimit's rows when the statement's text could not be rewritten
// for it (a procedure call, an OUTPUT clause). When withheld is true, rows are
// drained without being emitted so the wire advances to any next result set.
func streamRows(
	rows *sql.Rows,
	columns []driver.Column,
	columnTypes []*sql.ColumnType,
	maxResultBytes int64,
	rowLimit int,
	withheld bool,
	stream driver.ResultStream,
) (truncated bool, stmtErr error, streamErr error) {
	if len(columns) == 0 {
		if err := rows.Err(); err != nil {
			return false, err, nil
		}
		return false, nil, nil
	}
	if withheld {
		for rows.Next() {
		}
		if err := rows.Err(); err != nil {
			return false, err, nil
		}
		return false, nil, nil
	}
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	dest := make([]any, len(columns))
	for i, columnType := range columnTypes {
		dest[i] = makeValueByTypeName(columnType.DatabaseTypeName())
	}
	keptRows := 0
	for rows.Next() {
		// Past the row limit the set is still read to its end, so the server
		// finishes it and the request can reach the next one; no more rows are
		// kept.
		if rowLimit > 0 && keptRows >= rowLimit {
			continue
		}
		resetScanDest(dest)
		if err := rows.Scan(dest...); err != nil {
			return batcher.Truncated(), err, nil
		}
		row := batcher.NextRow()
		for i, columnType := range columnTypes {
			row[i] = convertValue(columnType.DatabaseTypeName(), columnType, dest[i])
		}
		keptRows++
		trunc, cbErr := batcher.Commit()
		if cbErr != nil {
			return batcher.Truncated(), nil, cbErr
		}
		if trunc {
			// The client learns of the next result set only as it reads
			// past this one's end, so the rest is read and dropped.
			for rows.Next() {
			}
			break
		}
	}
	if err := rows.Err(); err != nil {
		return batcher.Truncated(), err, nil
	}
	if cbErr := batcher.Flush(); cbErr != nil {
		return batcher.Truncated(), nil, cbErr
	}
	return batcher.Truncated(), nil, nil
}

func resetScanDest(dest []any) {
	for _, target := range dest {
		switch raw := target.(type) {
		case *[]byte:
			*raw = nil
		case *gomssqldb.NullUniqueIdentifier:
			raw.Valid = false
		}
	}
}

type rowsCollector struct {
	rows [][]driver.Value
}

func (*rowsCollector) OnResultStart(driver.ResultHeader) error { return nil }
func (c *rowsCollector) OnRows(rows [][]driver.Value) error {
	for _, row := range rows {
		c.rows = append(c.rows, slices.Clone(row))
	}
	return nil
}
func (*rowsCollector) OnResultEnd(driver.ResultEnd) error { return nil }

// readRows reads one result set, stopping at maxResultBytes, and after
// rowLimit's rows when the statement's text could not be rewritten for it (a
// procedure call, an OUTPUT clause).
func readRows(rows *sql.Rows, maxResultBytes int64, rowLimit int) (*driver.Result, error) {
	columns, columnTypes, err := readColumns(rows)
	if err != nil {
		return nil, err
	}
	collector := &rowsCollector{}
	truncated, stmtErr, _ := streamRows(rows, columns, columnTypes, maxResultBytes, rowLimit, false, collector)
	if stmtErr != nil {
		return nil, stmtErr
	}
	return &driver.Result{
		Columns:   columns,
		Rows:      collector.rows,
		Truncated: truncated,
	}, nil
}

// withholdRows empties a result set of a procedure call or an OUTPUT clause,
// whose rows masking cannot trace to columns.
func withholdRows(result *driver.Result) {
	if len(result.Columns) == 0 {
		return
	}
	result.Rows = nil
	result.Truncated = false
	result.Err = errWithheldRows
}

// getStmtType classifies the statement's AST, which the parser already read.
func getStmtType(node ast.Node) (stmtType, error) {
	return classifyStmtType(node)
}

func classifyStmtType(node ast.Node) (stmtType, error) {
	switch n := node.(type) {
	case *ast.SelectStmt:
		if mssqlanalysis.HasSelectInto(n) {
			// SELECT ... INTO materialises a new table: no result set, only a row count.
			return stmtTypeRowCountGenerating, nil
		}
		if assignsVariables(n) {
			// SELECT @v = ... returns no result set or row count.
			return stmtTypeUnknown, nil
		}
		return stmtTypeResultSetGenerating | stmtTypeRowCountGenerating, nil

	case *ast.InsertStmt:
		return dmlStmtType(n.OutputClause), nil
	case *ast.UpdateStmt:
		return dmlStmtType(n.OutputClause), nil
	case *ast.DeleteStmt:
		return dmlStmtType(n.OutputClause), nil
	case *ast.MergeStmt:
		return dmlStmtType(n.OutputClause), nil

	case *ast.ReceiveStmt:
		if n.IntoVar == "" && !receiveAssignsVariables(n) {
			// RECEIVE without INTO returns the messages it consumed, unless every
			// column it names is assigned to a variable.
			return stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeUntraced, nil
		}
		return stmtTypeRowCountGenerating, nil

	case *ast.ReadtextStmt:
		// READTEXT returns the text it read, which no column of the statement
		// traces.
		return stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeUntraced, nil

	case *ast.BulkInsertStmt, *ast.InsertBulkStmt, *ast.CopyIntoStmt,
		*ast.WritetextStmt, *ast.UpdatetextStmt:
		return stmtTypeRowCountGenerating, nil

	case *ast.ExecStmt:
		return stmtTypeProcedure, nil

	case *ast.SetOptionStmt:
		// One SET can list several options, as in SET ANSI_NULLS, NOEXEC ON.
		for _, option := range n.Options {
			if strings.EqualFold(option, "NOEXEC") || strings.EqualFold(option, "PARSEONLY") {
				// These skip statements without an error, so the result sets that do
				// arrive could not be matched to their statements.
				return stmtTypeUnknown, fmt.Errorf("SET %s is not supported", strings.ToUpper(option))
			}
		}
		return stmtTypeUnknown, nil

	case *ast.IfStmt, *ast.WhileStmt, *ast.BeginEndStmt, *ast.TryCatchStmt,
		*ast.ReturnStmt, *ast.BreakStmt, *ast.ContinueStmt, *ast.GotoStmt,
		*ast.LabelStmt, *ast.WaitForStmt:
		return stmtTypeUnknown, errors.New("unsupported control flow statement")

	default:
		return stmtTypeUnknown, nil
	}
}

// dmlStmtType classifies a data modification, which also returns the affected
// rows as a result set when its OUTPUT clause has no INTO.
func dmlStmtType(output *ast.OutputClause) stmtType {
	if output != nil && output.IntoTable == nil {
		return stmtTypeResultSetGenerating | stmtTypeRowCountGenerating | stmtTypeOutput
	}
	return stmtTypeRowCountGenerating
}

// receiveAssignsVariables reports whether every column a RECEIVE names is
// assigned to a local variable, which returns no rows.
func receiveAssignsVariables(receive *ast.ReceiveStmt) bool {
	if receive.Columns == nil || receive.AllColumns || len(receive.Columns.Items) == 0 {
		return false
	}
	for _, item := range receive.Columns.Items {
		column, ok := item.(*ast.ReceiveColumn)
		if !ok {
			return false
		}
		if _, ok := column.Expr.(*ast.SelectAssign); !ok {
			return false
		}
	}
	return true
}

func assignsVariables(sel *ast.SelectStmt) bool {
	if sel.TargetList == nil {
		return false
	}
	for _, item := range sel.TargetList.Items {
		if target, ok := item.(*ast.ResTarget); ok {
			if _, ok := target.Val.(*ast.SelectAssign); ok {
				return true
			}
		}
	}
	return false
}

// serverError is what the server said, as the text Bytebase shows, with the
// client's error still reachable through errors.As.
type serverError struct {
	text string
	err  error
}

func (e *serverError) Error() string { return e.text }
func (e *serverError) Unwrap() error { return e.err }

// unpackMSSQLError reports every message the server sent, with the fields
// Bytebase shows for one.
func unpackMSSQLError(err error) error {
	var e gomssqldb.Error
	if !errors.As(err, &e) {
		return err
	}
	if len(e.All) <= 1 {
		return &serverError{text: formatMSSQLError(e), err: err}
	}
	var messages []string
	for _, message := range e.All {
		if message.Message == "" {
			continue
		}
		messages = append(messages, formatMSSQLError(message))
	}
	return &serverError{text: strings.Join(messages, "\n"), err: err}
}

func formatMSSQLError(e gomssqldb.Error) string {
	b := new(strings.Builder)
	if len(e.ProcName) > 0 {
		fmt.Fprintf(b, "Msg %d, Level %d, State %d, Server %s, Procedure %s, Line %d\n", e.Number, e.Class, e.State, e.ServerName, e.ProcName, e.LineNo)
	} else {
		fmt.Fprintf(b, "Msg %d, Level %d, State %d, Server %s, Line %d\n", e.Number, e.Class, e.State, e.ServerName, e.LineNo)
	}
	b.WriteString(e.Message)
	return b.String()
}

// makeValueByTypeName returns the scan target for a column type.
func makeValueByTypeName(typeName string) any {
	switch typeName {
	case "UNIQUEIDENTIFIER":
		return new(gomssqldb.NullUniqueIdentifier)
	case "TINYINT", "SMALLINT", "INT", "BIGINT":
		return new(sql.NullInt64)
	case "VARCHAR", "NVARCHAR", "CHAR", "NCHAR", "TEXT", "NTEXT", "XML":
		return new(sql.NullString)
	case "REAL", "FLOAT":
		return new(sql.NullFloat64)
	case "BIT":
		// Every SQL editor shows 0/1 for BIT, so the value converts to an integer.
		return new(sql.NullBool)
	case "DECIMAL", "SMALLMONEY", "MONEY":
		return new(sql.NullString)
	case "TIME", "DATE", "SMALLDATETIME", "DATETIME", "DATETIME2", "DATETIMEOFFSET":
		return new(sql.NullTime)
	case "VARBINARY", "IMAGE", "BINARY", "SQL_VARIANT", "GEOMETRY", "GEOGRAPHY":
		return new([]byte)
	default:
		// An unknown type is read as text, which most values survive.
		return new(sql.NullString)
	}
}

// convertValue turns one scanned value into the contract's value.
func convertValue(typeName string, columnType *sql.ColumnType, value any) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *[]byte:
		if *raw != nil {
			return driver.Value{Kind: driver.Bytes, Bytes: *raw}
		}
	case *sql.NullBool:
		if raw.Valid {
			var v int64
			if raw.Bool {
				v = 1
			}
			return driver.Value{Kind: driver.Int64, Int64: v}
		}
	case *sql.NullFloat64:
		if raw.Valid {
			return driver.Value{Kind: driver.Float64, Float64: raw.Float64}
		}
	case *gomssqldb.NullUniqueIdentifier:
		if raw.Valid {
			return driver.Value{Kind: driver.String, String: raw.UUID.String()}
		}
	case *sql.NullTime:
		if raw.Valid {
			switch columnType.DatabaseTypeName() {
			case "TIME":
				return driver.Value{Kind: driver.String, String: raw.Time.Format(time.TimeOnly)}
			case "DATE":
				return driver.Value{Kind: driver.String, String: raw.Time.Format(time.DateOnly)}
			}
			// The client reports a temporal column's fractional-seconds precision as
			// its scale, and nothing when the column declares none.
			_, scale, _ := columnType.DecimalSize()
			if typeName == "DATETIME" || typeName == "DATETIME2" || typeName == "SMALLDATETIME" {
				return driver.Value{Kind: driver.Timestamp, Time: raw.Time, Precision: int32(scale)}
			}
			return driver.Value{Kind: driver.TimestampTZ, Time: raw.Time, Precision: int32(scale)}
		}
	}
	return driver.Value{Kind: driver.Null}
}
