package driver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	mssqlanalysis "github.com/bytebase/omni/mssql/analysis"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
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
// the server sent. A batch the parser cannot read, and a statement it can read
// but not classify (control flow), is the call's error, with the results of the
// batches before it.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	// extras holds a procedure call's result sets after its first: they come
	// after every statement's result of the script, not after their batch's, so
	// a caller pairing results with the request's statements keeps its order.
	var results, extras []*driver.Result
	batch := mssqlanalysis.NewBatcher(script)
	for {
		command, err := batch.Next()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return results, fmt.Errorf("failed to get next batch for statement: %s: %w", batch.Batch().Text, err)
			}
			if v := batch.Batch(); v != nil && v.Text != "" {
				r, e, stop, err := s.queryBatch(ctx, v.Text, opts)
				results = append(results, r...)
				extras = append(extras, e...)
				if err != nil {
					return append(results, extras...), err
				}
				if stop {
					return append(results, extras...), nil
				}
			}
			break
		}
		if command == nil {
			continue
		}
		goCommand, ok := command.(*mssqlanalysis.GoCommand)
		if !ok {
			return results, fmt.Errorf("unsupported command type: %T", command)
		}
		v := batch.Batch()
		for i := uint(0); i < goCommand.Count; i++ {
			r, e, stop, err := s.queryBatch(ctx, v.Text, opts)
			results = append(results, r...)
			extras = append(extras, e...)
			if err != nil {
				return append(results, extras...), err
			}
			if stop {
				return append(results, extras...), nil
			}
		}
		batch.Reset()
	}
	results = append(results, extras...)
	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}

// batchStatement is one statement of a batch.
type batchStatement struct {
	text string
	node ast.Node
}

// queryBatch runs one batch and returns one result per statement, plus the
// further result sets a procedure call returns. stop reports that a statement
// failed, which ends the script; err reports that the batch could not be split
// or classified at all.
func (s *session) queryBatch(ctx context.Context, batch string, opts driver.QueryOptions) ([]*driver.Result, []*driver.Result, bool, error) {
	list, err := parser.Parse(batch)
	if err != nil {
		return nil, nil, true, err
	}
	if len(list.Items) == 0 {
		return nil, nil, false, nil
	}
	statements := make([]batchStatement, len(list.Items))
	for i, segment := range parser.StatementSegments(batch, list) {
		statements[i] = batchStatement{text: segment.Text, node: list.Items[i]}
	}

	if opts.Explain {
		return s.explainBatch(ctx, statements, opts)
	}
	return s.runBatch(ctx, statements, opts)
}

// explainBatch runs each statement under the session's plan output and returns
// the plan as the statement's result.
func (s *session) explainBatch(ctx context.Context, statements []batchStatement, opts driver.QueryOptions) ([]*driver.Result, []*driver.Result, bool, error) {
	showplan := showplanStatistic(opts.ExplainFormat)
	if _, err := s.conn.ExecContext(ctx, "SET "+showplan+" ON"); err != nil {
		return nil, nil, true, fmt.Errorf("failed to enable explain mode: %w", err)
	}
	defer func() {
		// A cancelled context cannot send the option; the session is dropped with it.
		_, _ = s.conn.ExecContext(context.WithoutCancel(ctx), "SET "+showplan+" OFF")
	}()

	results := make([]*driver.Result, 0, len(statements))
	for _, statement := range statements {
		start := time.Now()
		rows, err := s.conn.QueryContext(ctx, statement.text)
		var result *driver.Result
		if err != nil {
			result = &driver.Result{Err: err}
		} else {
			result, err = readRows(rows, opts.MaxResultBytes, 0)
			_ = rows.Close()
			if err != nil {
				result = &driver.Result{Err: err}
			}
		}
		result.Statement = statement.text
		result.Latency = time.Since(start)
		if result.Err != nil {
			results = append(results, result)
			return results, nil, true, nil
		}
		result.Plan = &driver.Plan{Format: showplanFormat(opts.ExplainFormat)}
		results = append(results, result)
	}
	return results, nil, false, nil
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
func (s *session) runBatch(ctx context.Context, statements []batchStatement, opts driver.QueryOptions) ([]*driver.Result, []*driver.Result, bool, error) {
	if len(statements) == 1 {
		results, extras, stop, err := s.runStatementAlone(ctx, statements[0], opts)
		return results, extras, stop, err
	}
	return s.runBatchTogether(ctx, statements, opts)
}

// runStatementAlone runs a lone statement, which reports its own affected rows.
// stop reports that the statement failed to run, which ends the script: a
// result whose rows masking withheld carries an error too, and does not.
func (s *session) runStatementAlone(ctx context.Context, statement batchStatement, opts driver.QueryOptions) ([]*driver.Result, []*driver.Result, bool, error) {
	t, err := getStmtType(statement.node)
	if err != nil {
		return nil, nil, true, err
	}
	text := statement.text
	if t&(stmtTypeResultSetGenerating|stmtTypeProcedure) != 0 {
		text = withResultLimit(text, opts.Limit)
	}
	start := time.Now()
	var results []*driver.Result
	switch {
	case t&(stmtTypeResultSetGenerating|stmtTypeProcedure) != 0:
		results, err = s.queryStatement(ctx, text, opts)
	case t&stmtTypeRowCountGenerating != 0:
		results, err = s.execStatement(ctx, text)
	default:
		results, err = s.runStatementWithoutACount(ctx, text)
	}
	if err != nil {
		return []*driver.Result{{Statement: text, Err: unpackMSSQLError(err), Latency: time.Since(start)}}, nil, true, nil
	}
	for _, result := range results {
		result.Statement = text
		result.Latency = time.Since(start)
		if opts.MaskingEnabled && t&(stmtTypeProcedure|stmtTypeOutput|stmtTypeUntraced) != 0 && len(result.Columns) > 0 {
			withholdRows(result)
		}
	}
	// A procedure call's result sets after its first are extras: the
	// statement's own result is the first one.
	if t&stmtTypeProcedure != 0 && len(results) > 1 {
		return results[:1], results[1:], false, nil
	}
	return results, nil, false, nil
}

// runBatchTogether sends the whole batch in one request and gives each statement
// the result set the server returned for it.
func (s *session) runBatchTogether(ctx context.Context, statements []batchStatement, opts driver.QueryOptions) ([]*driver.Result, []*driver.Result, bool, error) {
	start := time.Now()
	types := make([]stmtType, 0, len(statements))
	texts := make([]string, 0, len(statements))
	batchText := new(strings.Builder)
	for _, statement := range statements {
		t, err := getStmtType(statement.node)
		if err != nil {
			return nil, nil, true, err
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

	rows, err := s.conn.QueryContext(ctx, batchText.String())
	if err != nil {
		return nil, nil, true, unpackMSSQLError(err)
	}
	defer rows.Close()

	var resultSets []*driver.Result
	for {
		result, err := readRows(rows, opts.MaxResultBytes, opts.Limit)
		if err != nil {
			return nil, nil, true, unpackMSSQLError(err)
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
		return nil, nil, true, unpackMSSQLError(err)
	}

	results, extras, err := matchResults(texts, types, resultSets)
	if err != nil {
		return nil, nil, true, err
	}
	latency := time.Since(start)
	out := make([]*driver.Result, 0, len(results))
	for i, matched := range results {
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
		out = append(out, result)
	}
	extraResults := make([]*driver.Result, 0, len(extras))
	for _, matched := range extras {
		if opts.MaskingEnabled && matched.withheld && len(matched.result.Columns) > 0 {
			withholdRows(matched.result)
		}
		extraResults = append(extraResults, matched.result)
	}
	return out, extraResults, false, nil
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
		return nil, nil, errors.New("cannot match the batch's result sets to its statements; a procedure call that returns rows must be the only statement in its batch that does, so separate the others with GO")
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

// queryStatement runs one statement that returns rows, one Result per result
// set the server sends.
func (s *session) queryStatement(ctx context.Context, statement string, opts driver.QueryOptions) ([]*driver.Result, error) {
	rows, err := s.conn.QueryContext(ctx, statement)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*driver.Result
	for {
		result, err := readRows(rows, opts.MaxResultBytes, opts.Limit)
		if err != nil {
			return results, err
		}
		results = append(results, result)
		if !rows.NextResultSet() {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return results, err
	}
	return results, nil
}

// runStatementWithoutACount runs one statement that reports neither rows nor a
// count, such as DDL, SET, DECLARE or SELECT @v = ..., which affects 0 rows.
func (s *session) runStatementWithoutACount(ctx context.Context, statement string) ([]*driver.Result, error) {
	if _, err := s.conn.ExecContext(ctx, statement); err != nil {
		return nil, err
	}
	return []*driver.Result{{AffectedRows: new(int64)}}, nil
}

// execStatement runs one statement that reports no rows, as its affected count.
func (s *session) execStatement(ctx context.Context, statement string) ([]*driver.Result, error) {
	sqlResult, err := s.conn.ExecContext(ctx, statement)
	if err != nil {
		return nil, err
	}
	affected, err := sqlResult.RowsAffected()
	if err != nil {
		// A DDL statement reports no count, which the client reports as an error.
		affected = 0
	}
	return []*driver.Result{{AffectedRows: &affected}}, nil
}

// readRows reads one result set, stopping at maxResultBytes, and after
// rowLimit's rows when the statement's text could not be rewritten for it (a
// procedure call, an OUTPUT clause).
func readRows(rows *sql.Rows, maxResultBytes int64, rowLimit int) (*driver.Result, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	for i, columnType := range columnTypes {
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(columnType.DatabaseTypeName()),
		}
	}
	result := &driver.Result{Columns: columns}
	totalBytes := driver.HeaderByteSize(columns)
	if len(columns) == 0 {
		return result, nil
	}
	for rows.Next() {
		// Past the row limit the set is still read to its end, so the server
		// finishes it and the request can reach the next one; no more rows are
		// kept.
		if rowLimit > 0 && len(result.Rows) >= rowLimit {
			continue
		}
		dest := make([]any, len(columns))
		for i, columnType := range columnTypes {
			dest[i] = makeValueByTypeName(columnType.DatabaseTypeName())
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		row := make([]driver.Value, len(columns))
		for i, columnType := range columnTypes {
			row[i] = convertValue(columnType.DatabaseTypeName(), columnType, dest[i])
		}
		result.Rows = append(result.Rows, row)
		if maxResultBytes > 0 {
			totalBytes += driver.RowByteSize(row)
			if totalBytes > maxResultBytes {
				result.Truncated = true
				// The client learns of the next result set only as it reads
				// past this one's end, so the rest is read and dropped.
				for rows.Next() {
				}
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// withholdRows empties a result set of a procedure call or an OUTPUT clause,
// whose rows masking cannot trace to columns.
func withholdRows(result *driver.Result) {
	if len(result.Columns) == 0 {
		return
	}
	result.Rows = nil
	// The sentence is Bytebase's own, shown to the user as it stands.
	result.Err = errors.New("Rows returned by a procedure call or an OUTPUT clause are hidden because data masking can't be applied to them.") //nolint:staticcheck // the text is the message Bytebase shows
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
