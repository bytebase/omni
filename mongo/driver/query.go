package driver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	mongoanalysis "github.com/bytebase/omni/mongo/analysis"
	"github.com/bytebase/omni/mongo/ast"
	"github.com/bytebase/omni/mongo/parser"
)

// Session opens one session. MongoDB has no per-session state this driver
// sets, so a session is the driver itself.
func (d *Driver) Session(_ context.Context) (driver.Session, error) {
	return &session{driver: d}, nil
}

type session struct {
	driver *Driver
}

var _ driver.StreamSession = (*session)(nil)

func (*session) Close() error { return nil }

// Query runs each statement of script in order and returns one Result per
// statement run. Errors MongoDB's client returned stay the client's types (a
// mongo.CommandError, a shell parse error).
//
// A statement that fails ends the script with its error on its own Result.
// Only text the mongo parser cannot split at all is an error for the call,
// since then there is no statement to run.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs script as Query does and streams its rows into stream
// without materializing Result.Rows: a find and an aggregate hold one batch of
// their cursor at a time.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	nodes, err := parser.Parse(script)
	if err != nil {
		return failStatement(stream, driver.ResultHeader{Statement: trimStatement(script)}, err)
	}
	for stmtIdx, node := range nodes {
		header := driver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      trimStatement(script[node.GetLoc().Start:parser.StatementEnd(script, node)]),
		}
		limit, maxResultBytes := rowLimit(node, opts), opts.MaxResultBytes
		if opts.Explain {
			explained, err := mongoanalysis.Engine.Explain(header.Statement, analysis.ExplainFormatJSON)
			if err != nil {
				return failStatement(stream, header, err)
			}
			// A plan of a statement the caller did not write answers the wrong
			// question, so no row limit applies: limiting the query a plan
			// covers would change the plan rather than the reading of it.
			header.Statement, limit, maxResultBytes = explained, 0, 0
		}
		failed, err := s.streamStatement(ctx, header, limit, maxResultBytes, stream)
		if err != nil {
			return err
		}
		if failed {
			break
		}
	}
	return nil
}

// rowLimit is the rows QueryOptions.Limit caps a statement to. A count gets
// none: the client applies the cap to the count itself, so a limit meant for
// the rows an editor shows would change what the count counted.
func rowLimit(node ast.Node, opts driver.QueryOptions) int {
	if opts.Limit <= 0 {
		return 0
	}
	if analyzed := mongoanalysis.Analyze(node); analyzed != nil && analyzed.Operation == mongoanalysis.OpCount {
		return 0
	}
	return opts.Limit
}

// errStop ends a read the byte cap or a callback ended.
var errStop = errors.New("stop reading")

// streamStatement runs the statement header names, capping its rows at limit
// when that is positive and at maxResultBytes when that is. Its result is one
// TEXT column whose rows are the values as relaxed Extended JSON, which is what
// the editor shows. It reports whether the statement failed, which ends the
// script; the error is the stream's own.
func (s *session) streamStatement(ctx context.Context, header driver.ResultHeader, limit int, maxResultBytes int64, stream driver.ResultStream) (failed bool, streamErr error) {
	startTime := time.Now()
	header.Columns = []driver.Column{{Name: "result", TypeName: "TEXT"}}
	if err := stream.OnResultStart(header); err != nil {
		return false, err
	}
	batcher := driver.NewRowBatcher(header.Columns, maxResultBytes, stream)
	err := s.driver.client.Stream(ctx, s.driver.databaseName, header.Statement, int64(limit), func(value any) error {
		text, err := marshalValueToExtJSON(value)
		if err != nil {
			// Bytebase logged this and showed the value's Go spelling; the
			// driver contract has no logger, so the reading stays.
			text = fmt.Sprintf("%v", value)
		}
		batcher.NextRow()[0] = driver.Value{Kind: driver.String, String: text}
		truncated, err := batcher.Commit()
		if err != nil {
			streamErr = err
		}
		if err != nil || truncated {
			return errStop
		}
		return nil
	})
	if streamErr != nil {
		return false, streamErr
	}
	if err != nil && !errors.Is(err, errStop) {
		return true, stream.OnResultEnd(driver.ResultEnd{Err: err, Latency: time.Since(startTime)})
	}
	if err := batcher.Flush(); err != nil {
		return false, err
	}
	return false, stream.OnResultEnd(driver.ResultEnd{
		Truncated: batcher.Truncated(),
		Latency:   time.Since(startTime),
		Plan:      describePlan(header.Statement),
	})
}

// failStatement reports a statement that failed before it ran.
func failStatement(stream driver.ResultStream, header driver.ResultHeader, err error) error {
	if cbErr := stream.OnResultStart(header); cbErr != nil {
		return cbErr
	}
	return stream.OnResultEnd(driver.ResultEnd{Err: err})
}

// describePlan reports the plan a statement hands back when it ran as a query,
// which is only when the statement asks for its own plan.
func describePlan(statement string) *driver.Plan {
	format, executed, ok := mongoanalysis.DescribeExplain(statement)
	if !ok {
		return nil
	}
	return &driver.Plan{Format: strings.ToUpper(format), Executed: executed}
}

// trimStatement trims a segment the way Bytebase's query path trimmed the
// statement it sent, so a caller reads the text without its padding.
func trimStatement(statement string) string {
	return strings.Trim(statement, " \t\n\r\f;")
}

// marshalValueToExtJSON marshals a value to Extended JSON (relaxed) format.
// The frontend expects each row to be a JSON object with key-value pairs, so a
// value that is not a document is wrapped in an object with a "value" key:
// Extended JSON has no top-level scalar, and a distinct value would otherwise
// be rendered as its Go spelling.
func marshalValueToExtJSON(v any) (string, error) {
	toMarshal := v
	if !isDocument(v) {
		toMarshal = bson.M{"value": v}
	}
	jsonBytes, err := bson.MarshalExtJSON(toMarshal, false, false)
	if err != nil {
		return "", err
	}
	return string(normalizeExtJSONNumbers(jsonBytes)), nil
}

// isDocument reports whether v renders as a document or an array, the values a
// row shows as themselves.
func isDocument(v any) bool {
	switch v.(type) {
	case bson.D, bson.M, bson.A, []any, map[string]any:
		return true
	}
	return false
}
