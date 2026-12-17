package driver

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/databricks/databricks-sdk-go"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/driver"
)

var _ driver.StreamSession = (*session)(nil)

// session is the driver: the SQL Statement Execution API has no session state a
// statement can set, so each statement carries its own catalog and schema.
type session struct {
	driver *Driver
}

// Session returns a session over the driver's workspace and warehouse.
func (d *Driver) Session(context.Context) (driver.Session, error) {
	return &session{driver: d}, nil
}

// Close releases nothing.
func (*session) Close() error {
	return nil
}

// Query runs each statement of script in order and returns one Result per
// statement run. A statement that fails ends the script: its Result carries the
// error, and the error returned is nil. An error returned means the script
// could not be split.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs script as Query does and streams its rows into stream
// without materializing Result.Rows: one chunk of a result is held at a time.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	commands, err := splitCommands(script)
	if err != nil {
		return fmt.Errorf("failed to split statements: %w", err)
	}
	for stmtIdx, command := range commands {
		statement := dbxanalysis.TrimStatement(command.Text)
		if opts.Explain {
			explained, err := dbxanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		}
		header := driver.ResultHeader{StatementIndex: stmtIdx, Statement: statement}
		failed, err := s.streamStatement(ctx, header, opts, stream)
		if err != nil {
			return err
		}
		if failed {
			break
		}
	}
	return nil
}

// streamStatement runs the statement header names. It reports whether the
// statement failed, which ends the script; the error is the stream's own.
func (s *session) streamStatement(ctx context.Context, header driver.ResultHeader, opts driver.QueryOptions, stream driver.ResultStream) (failed bool, streamErr error) {
	startTime := time.Now()
	fail := func(err error) (bool, error) {
		return true, stream.OnResultEnd(driver.ResultEnd{Err: err, Latency: time.Since(startTime)})
	}
	answer, err := s.driver.query(ctx, header.Statement, opts)
	if err != nil {
		if cbErr := stream.OnResultStart(header); cbErr != nil {
			return false, cbErr
		}
		return fail(err)
	}
	header.Columns = answer.columns
	if err := stream.OnResultStart(header); err != nil {
		return false, err
	}

	batcher := driver.NewRowBatcher(answer.columns, opts.MaxResultBytes, stream)
	capped := false
	for more := true; more && !capped; {
		for _, cells := range answer.rows {
			if err := answer.decode(cells, batcher.NextRow()); err != nil {
				return fail(err)
			}
			if capped, err = batcher.Commit(); err != nil {
				return false, err
			}
			if capped {
				break
			}
		}
		if !capped {
			if more, err = answer.nextChunk(ctx); err != nil {
				return fail(err)
			}
		}
	}
	if err := batcher.Flush(); err != nil {
		return false, err
	}
	end := driver.ResultEnd{Truncated: answer.truncated || capped, Latency: time.Since(startTime)}
	if format, executed, ok := dbxanalysis.DescribeExplain(header.Statement); ok {
		end.Plan = &driver.Plan{Format: format, Executed: executed}
	}
	return false, stream.OnResultEnd(end)
}

func splitCommands(script string) ([]driver.Command, error) {
	statements, err := dbxanalysis.Engine.Split(script)
	if err != nil {
		return nil, err
	}
	commands := make([]driver.Command, 0, len(statements))
	for _, stmt := range statements {
		if stmt.Empty {
			continue
		}
		commands = append(commands, driver.Command{Text: stmt.Text, ByteStart: stmt.Start, ByteEnd: stmt.End})
	}
	return commands, nil
}

// queryStatement runs one statement and returns its whole answer, for the
// statements the driver itself asks.
func (d *Driver) queryStatement(ctx context.Context, statement string) (*driver.Result, error) {
	answer, err := d.execute(ctx, d.request(statement, driver.QueryOptions{}))
	if err != nil {
		return nil, err
	}
	result := &driver.Result{Statement: statement, Columns: answer.columns, Truncated: answer.truncated}
	for more := true; more; {
		for _, cells := range answer.rows {
			row := make([]driver.Value, len(answer.columns))
			if err := answer.decode(cells, row); err != nil {
				return nil, err
			}
			result.Rows = append(result.Rows, row)
		}
		if more, err = answer.nextChunk(ctx); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// statementAnswer is the answer of one statement that ran: its columns and one
// chunk of its rows at a time.
type statementAnswer struct {
	client      *databricks.WorkspaceClient
	statementID string
	columns     []driver.Column
	// truncated is whether the server cut the result short.
	truncated bool
	// rows is the chunk in hand, and next the index of the one after it, 0 at
	// the result's end.
	rows [][]string
	next int

	// external is whether the rows are in cloud storage, storage what reads
	// them there, read how many were, and total how many the service states.
	external    bool
	storage     *storage
	read, total int64
}

// request asks for statement's result with opts' schema and row limit.
func (d *Driver) request(statement string, opts driver.QueryOptions) dbsql.ExecuteStatementRequest {
	request := dbsql.ExecuteStatementRequest{
		Statement:   statement,
		WarehouseId: d.warehouseID,
		Catalog:     d.catalog,
		Schema:      opts.Schema,
	}
	// The user-selected row limit is the request's own row limit, as Bytebase
	// sent it, rather than a rewrite of the statement.
	if opts.Limit > 0 {
		request.RowLimit = int64(opts.Limit)
	}
	return request
}

// execute runs one statement through the warehouse. The SDK's ExecuteAndWait
// polls a long-running statement and returns the completed response, or the
// text of a FAILED status.
//
// A query states its columns even when it returned no rows; a command states
// neither columns nor an affected count.
func (d *Driver) execute(ctx context.Context, request dbsql.ExecuteStatementRequest) (*statementAnswer, error) {
	response, err := d.client.StatementExecution.ExecuteAndWait(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to execute statement: %w", err)
	}
	if response == nil {
		return nil, fmt.Errorf("no response")
	}

	answer := &statementAnswer{
		client:      d.client,
		statementID: response.StatementId,
		external:    request.Disposition == dbsql.DispositionExternalLinks,
		storage:     d.storage,
	}
	if response.Manifest != nil {
		answer.truncated = response.Manifest.Truncated
		answer.total = response.Manifest.TotalRowCount
		if response.Manifest.Schema != nil {
			answer.columns = toColumns(response.Manifest.Schema.Columns)
		}
	}
	if len(answer.columns) == 0 && dbxanalysis.ClassifyStatement(request.Statement) {
		return nil, fmt.Errorf("missing column info")
	}
	// An external result without links has no rows, which complete checks.
	if response.Result != nil && (!answer.external || len(response.Result.ExternalLinks) > 0) {
		if err := answer.take(ctx, 0, response.Result); err != nil {
			return nil, err
		}
	}
	return answer, nil
}

// nextChunk replaces the rows in hand with the chunk after them, and reports
// false when there is none.
func (a *statementAnswer) nextChunk(ctx context.Context) (bool, error) {
	index := a.next
	if index == 0 {
		return false, a.complete()
	}
	// The chunk in hand is read: let it go before the next one arrives.
	a.rows = nil
	data, err := a.fetchChunk(ctx, index)
	if err != nil {
		return false, err
	}
	if err := a.take(ctx, index, data); err != nil {
		return false, err
	}
	return true, nil
}

// fetchChunk asks the workspace for chunk index: its rows, or a new link to
// them.
func (a *statementAnswer) fetchChunk(ctx context.Context, index int) (*dbsql.ResultData, error) {
	data, err := a.client.StatementExecution.GetStatementResultChunkNByStatementIdAndChunkIndex(ctx, a.statementID, index)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch result chunk %d: %w", index, err)
	}
	if data == nil {
		return nil, fmt.Errorf("no result chunk %d", index)
	}
	return data, nil
}

// take puts the rows of chunk index in hand.
func (a *statementAnswer) take(ctx context.Context, index int, data *dbsql.ResultData) error {
	if a.external {
		return a.readExternal(ctx, index, data)
	}
	a.rows, a.next = data.DataArray, data.NextChunkIndex
	return nil
}

// complete fails an external result that ended before the rows the service
// states, so a missing link cannot pass for the result's end.
func (a *statementAnswer) complete() error {
	if a.external && !a.truncated && a.read < a.total {
		return fmt.Errorf("the result ended after %d of %d rows", a.read, a.total)
	}
	return nil
}

// decode converts one row's cells into row, which holds a value per column.
func (a *statementAnswer) decode(cells []string, row []driver.Value) error {
	if len(cells) != len(a.columns) {
		return fmt.Errorf("row has %d cells but the statement states %d columns", len(cells), len(a.columns))
	}
	for i, cell := range cells {
		value, err := toValue(a.columns[i].TypeName, cell)
		if err != nil {
			return fmt.Errorf("column %q: %w", a.columns[i].Name, err)
		}
		row[i] = value
	}
	return nil
}

// toColumns names the columns the statement returned. ColumnInfo.TypeName is
// the base type, which is what Bytebase reported; a complex type's full
// spelling is TypeText and is not used here.
func toColumns(columnInfo []dbsql.ColumnInfo) []driver.Column {
	columns := make([]driver.Column, len(columnInfo))
	for i, col := range columnInfo {
		columns[i] = driver.Column{
			Name:     col.Name,
			TypeName: strings.ToUpper(string(col.TypeName)),
		}
	}
	return columns
}

// toValue maps one JSON_ARRAY cell onto the contract's kinds, as Bytebase's
// conversion did: the typed primitives become typed values, and every other
// type stays the text the API stated. A JSON null is the empty string in this
// format, so an empty value in a non-STRING column is NULL; an empty STRING
// stays the empty string.
func toValue(typeName string, value string) (driver.Value, error) {
	switch strings.ToUpper(typeName) {
	case string(dbsql.ColumnInfoTypeNameBoolean):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return driver.Value{}, err
		}
		return driver.Value{Kind: driver.Bool, Bool: parsed}, nil
	case string(dbsql.ColumnInfoTypeNameBinary):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		return driver.Value{Kind: driver.Bytes, Bytes: []byte(value)}, nil
	case string(dbsql.ColumnInfoTypeNameShort), string(dbsql.ColumnInfoTypeNameInt):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return driver.Value{}, err
		}
		return driver.Value{Kind: driver.Int32, Int64: parsed}, nil
	case string(dbsql.ColumnInfoTypeNameLong):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return driver.Value{}, err
		}
		return driver.Value{Kind: driver.Int64, Int64: parsed}, nil
	case string(dbsql.ColumnInfoTypeNameFloat):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		parsed, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return driver.Value{}, err
		}
		return driver.Value{Kind: driver.Float32, Float64: parsed}, nil
	case string(dbsql.ColumnInfoTypeNameDouble):
		if value == "" {
			return driver.Value{Kind: driver.Null}, nil
		}
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return driver.Value{}, err
		}
		return driver.Value{Kind: driver.Float64, Float64: parsed}, nil
	default:
		if value == "" && !strings.EqualFold(typeName, string(dbsql.ColumnInfoTypeNameString)) {
			return driver.Value{Kind: driver.Null}, nil
		}
		return driver.Value{Kind: driver.String, String: value}, nil
	}
}
