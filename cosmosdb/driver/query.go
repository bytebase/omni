package driver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bytebase/omni/cosmosdb/parser"
	"github.com/bytebase/omni/driver"
)

// Session opens one session. Cosmos DB has no session state this driver sets,
// so a session is the driver itself.
func (d *Driver) Session(_ context.Context) (driver.Session, error) {
	return &session{driver: d}, nil
}

type session struct {
	driver *Driver
}

var _ driver.StreamSession = (*session)(nil)

func (*session) Close() error { return nil }

// Query runs each statement of script in order in the container QueryOptions.Schema
// names and returns one Result per statement run. A statement that fails ends
// the script: its Result carries the error and nothing after it runs.
//
// The script is split at its top-level semicolons by parser.Split, so a
// statement's boundaries are the query language's punctuation. Each statement
// goes to the container on its own: the query language has no statement
// terminator, and the gateway rejects text holding two.
//
// A statement the query language does not parse is that statement's error, as
// Bytebase's driver answered it; a call without a container is the call's
// error, because there is no query to run at all.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	results, err := driver.CollectResults(ctx, s, script, opts)
	if err != nil {
		return nil, err
	}
	for _, r := range results {
		if len(r.Columns) == 0 {
			r.Columns = defaultResultColumns()
		}
	}
	return results, nil
}

func defaultResultColumns() []driver.Column {
	return []driver.Column{{Name: "result", TypeName: "TEXT"}}
}

// QueryStream runs each statement of script in order in the container
// QueryOptions.Schema names and streams rows into stream without materializing
// Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	if opts.Schema == "" {
		return errors.New("container argument is required for CosmosDB")
	}

	var statements []parser.Segment
	for _, segment := range parser.Split(script) {
		if segment.Empty() {
			continue
		}
		statements = append(statements, segment)
	}
	if len(statements) == 0 {
		return nil
	}

	for stmtIdx, statement := range statements {
		stop, err := s.streamStatement(ctx, stmtIdx, statement.Text, opts, stream)
		if err != nil {
			return err
		}
		if stop {
			break
		}
	}
	return nil
}

// streamStatement runs one statement of a script, or reads its plan when the
// caller asked for that.
func (s *session) streamStatement(
	ctx context.Context,
	stmtIdx int,
	statement string,
	opts driver.QueryOptions,
	stream driver.ResultStream,
) (stop bool, streamErr error) {
	startTime := time.Now()
	columns := defaultResultColumns()
	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
		Columns:        columns,
	}); cbErr != nil {
		return false, cbErr
	}

	// Allow `SELECT * FROM {container} [alias]` only.
	if _, err := parser.Parse(statement); err != nil {
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     fmt.Errorf("support simple SELECT statement for Cosmos DB engine only, err: %s", err.Error()),
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}

	req := PageRequest{
		Database:  s.driver.databaseName,
		Container: opts.Schema,
		Statement: statement,
	}
	if opts.Explain {
		return s.streamExplain(ctx, req, stream, startTime)
	}

	req.Limit = opts.Limit
	// TODO(zp): Rewrite limit while parser supported.
	// The page size is the caller's limit, up to the page the gateway serves
	// of its own accord: a smaller limit reads one page of its rows, and a
	// larger one asks for that page rather than leaving the size to the
	// gateway.
	if opts.Limit > 0 {
		req.PageSize = int32(min(opts.Limit, gatewayPageSize))
	}

	batcher := driver.NewRowBatcher(columns, opts.MaxResultBytes, stream)
	rowCount := 0
	var cbErr error
	emitItems := func(items [][]byte) bool {
		for _, item := range items {
			row := batcher.NextRow()
			row[0] = driver.Value{Kind: driver.String, String: string(item)}
			truncated, err := batcher.Commit()
			if err != nil {
				cbErr = err
				return false
			}
			rowCount++
			if truncated || (opts.Limit > 0 && rowCount >= opts.Limit) {
				return false
			}
		}
		return true
	}

	_, err := streamEveryPartition(ctx, s.driver.client, req, emitItems)

	if cbErr != nil {
		return false, cbErr
	}
	if err != nil {
		stmtErr := err
		if !isContainerOpenError(err) {
			stmtErr = fmt.Errorf("failed to read more items: %w", err)
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     stmtErr,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	if cbErr := batcher.Flush(); cbErr != nil {
		return false, cbErr
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Truncated: batcher.Truncated(),
		Latency:   time.Since(startTime),
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

// streamExplain emits the plan the gateway states for req.Statement, which is
// the plan the client's query engine runs a cross-partition query from. The
// statement does not run: the plan is one row of the gateway's JSON.
func (s *session) streamExplain(ctx context.Context, req PageRequest, stream driver.ResultStream, startTime time.Time) (bool, error) {
	plan, err := s.driver.client.Plan(ctx, req)
	if err != nil {
		stmtErr := err
		if !isContainerOpenError(err) {
			stmtErr = fmt.Errorf("failed to read the query plan: %w", err)
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     stmtErr,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	if cbErr := stream.OnRows([][]driver.Value{{{Kind: driver.String, String: string(plan)}}}); cbErr != nil {
		return false, cbErr
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Latency: time.Since(startTime),
		Plan:    &driver.Plan{Format: "JSON"},
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

// streamEveryPartition streams every page of the query, and, when the gateway
// refuses to serve a cross-partition query itself, runs it again through the
// client's query engine.
//
// The gateway serves what it can on its own; an aggregate, DISTINCT, ORDER BY,
// TOP, OFFSET/LIMIT or GROUP BY that spans partitions it refuses with a
// BadRequest instead, and the query then runs again through the pure-Go engine,
// which merges the per-partition streams itself.
//
// Only a query that has returned nothing yet can switch: once the gateway has
// handed back a continuation token, the engine cannot resume from it.
func streamEveryPartition(ctx context.Context, c Client, req PageRequest, onPage func(items [][]byte) bool) (int, error) {
	stopped := false
	wrapped := func(items [][]byte) bool {
		if !onPage(items) {
			stopped = true
			return false
		}
		return true
	}
	pages, err := c.StreamPages(ctx, req, wrapped)
	if err == nil || stopped || pages > 0 || !isCrossPartitionUnsupported(err) {
		return pages, err
	}
	req.Engine = true
	return c.StreamPages(ctx, req, onPage)
}

// isContainerOpenError reports whether err is the container the driver could
// not open, whose message the query reports as its own.
func isContainerOpenError(err error) bool {
	var openErr *containerOpenError
	return errors.As(err, &openErr)
}
