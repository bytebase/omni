package driver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/dynamodb/parser"
)

// Session opens one session. DynamoDB has no session state this driver sets,
// so a session is the driver itself.
func (d *Driver) Session(_ context.Context) (driver.Session, error) {
	return &session{driver: d}, nil
}

type session struct {
	driver *Driver
}

var _ driver.StreamSession = (*session)(nil)

func (*session) Close() error { return nil }

// Query runs each statement of script and returns one Result per statement
// run. A statement that fails ends the script: its Result carries the error and
// nothing after it runs.
//
// A statement's rows are the items its answer held, one row per item, and its
// columns are the attributes those items named, sorted by name. An item that
// leaves an attribute out, or a later item that names an attribute the earlier
// ones did not, is a nil cell for that row: DynamoDB's items are schemaless, and
// the columns of one answer are the union over it.
//
// QueryOptions.Limit caps the rows the result holds and QueryOptions.MaxResultBytes
// the bytes it takes, both while the answer is read: the driver asks no further
// page once it has the rows, and stops adding them once their encoded size
// passes the byte cap.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs script as Query does and streams its rows into stream
// without materializing Result.Rows. A result's columns are the attributes of
// every item it holds, so the items of one statement are read before its first
// row is delivered, and each is let go once its row is.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	if opts.Explain {
		return errors.New("DynamoDB does not support EXPLAIN")
	}
	for stmtIdx, statement := range splitStatements(script) {
		startTime := time.Now()
		header := driver.ResultHeader{StatementIndex: stmtIdx, Statement: statement.Text}
		read, err := s.driver.readItems(ctx, statement.Text, opts)
		if err != nil {
			if cbErr := stream.OnResultStart(header); cbErr != nil {
				return cbErr
			}
			return stream.OnResultEnd(driver.ResultEnd{Err: err, Latency: time.Since(startTime)})
		}
		var columnOf []int
		header.Columns, columnOf = read.columns()
		if err := stream.OnResultStart(header); err != nil {
			return err
		}
		truncated, err := read.streamRows(header.Columns, columnOf, opts.MaxResultBytes, stream)
		if err != nil {
			return err
		}
		if err := stream.OnResultEnd(driver.ResultEnd{Truncated: truncated, Latency: time.Since(startTime)}); err != nil {
			return err
		}
	}
	return nil
}

// splitStatements hands a script to parser.Split, so statement boundaries are
// the PartiQL grammar's judgment, and drops the segments that hold no
// statement.
func splitStatements(script string) []parser.Segment {
	var statements []parser.Segment
	for _, segment := range parser.Split(script) {
		if segment.Empty() {
			continue
		}
		statements = append(statements, segment)
	}
	return statements
}

// itemSet is the items one statement answered, each holding the attributes it
// named and no others.
type itemSet struct {
	// attributes numbers the attribute names in the order the items named them,
	// and types is each one's type, which is the type of the last item that set
	// it.
	attributes map[string]int
	types      []string
	items      [][]attribute
}

// attribute is one attribute an item named.
type attribute struct {
	number int
	value  driver.Value
}

// readItems reads the items statement answers, page by page.
func (d *Driver) readItems(ctx context.Context, statement string, opts driver.QueryOptions) (*itemSet, error) {
	request := StatementRequest{
		Statement: statement,
	}
	if opts.Limit > 0 {
		request.Limit = int32(opts.Limit)
	}

	read := &itemSet{attributes: map[string]int{}}
	// What the caller may receive is measured while the answer is read, so a
	// read the byte cap stops does not ask for the pages after it: the cells an
	// item carried are added as it arrives, and no page is asked for once the
	// cap is passed. The exact cut of the rows is streamRows', where the columns
	// and their framing are known: this measure is a lower bound of the same
	// size, so it passes the cap only where the rows do.
	ingestedBytes := int64(0)
	for {
		answer, err := d.client.ExecuteStatement(ctx, request)
		if err != nil {
			return nil, err
		}
		for _, item := range answer.Items {
			ingestedBytes += read.add(item)
			if opts.MaxResultBytes > 0 && ingestedBytes > opts.MaxResultBytes {
				return read, nil
			}
		}
		if answer.NextToken == "" {
			return read, nil
		}
		if opts.Limit > 0 {
			if len(read.items) >= opts.Limit {
				// The rows the caller asked for are read: the rest of the answer
				// is not, whatever the endpoint's next page holds.
				return read, nil
			}
			request.Limit = int32(opts.Limit - len(read.items))
		}
		request.NextToken = answer.NextToken
	}
}

// add appends item and returns the bytes its values take.
func (r *itemSet) add(item map[string]types.AttributeValue) int64 {
	var size int64
	attributes := make([]attribute, 0, len(item))
	for name, attributeValue := range item {
		number, ok := r.attributes[name]
		if !ok {
			number = len(r.types)
			r.attributes[name] = number
			r.types = append(r.types, "")
		}
		r.types[number] = attributeType(attributeValue)
		value, err := convertAttributeValueToValue(attributeValue)
		if err != nil {
			value = driver.Value{Kind: driver.String, String: err.Error()}
		}
		size += value.ByteSize()
		attributes = append(attributes, attribute{number: number, value: value})
	}
	r.items = append(r.items, attributes)
	return size
}

// columns returns a column per attribute, sorted by name, and the column each
// attribute's number has. An answer whose items named no attribute has none.
func (r *itemSet) columns() ([]driver.Column, []int) {
	var columns []driver.Column
	columnOf := make([]int, len(r.types))
	for _, name := range slices.Sorted(maps.Keys(r.attributes)) {
		number := r.attributes[name]
		columnOf[number] = len(columns)
		columns = append(columns, driver.Column{Name: name, TypeName: r.types[number]})
	}
	return columns, columnOf
}

// streamRows delivers one row per item and lets go of each item as it does. An
// attribute an item did not name is NULL in its row.
func (r *itemSet) streamRows(columns []driver.Column, columnOf []int, maxResultBytes int64, stream driver.ResultStream) (truncated bool, err error) {
	if len(columns) == 0 {
		return false, nil
	}
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	for i, item := range r.items {
		row := batcher.NextRow()
		for j := range row {
			row[j] = driver.Value{Kind: driver.Null}
		}
		for _, attribute := range item {
			row[columnOf[attribute.number]] = attribute.value
		}
		r.items[i] = nil
		truncated, err := batcher.Commit()
		if err != nil || truncated {
			return truncated, err
		}
	}
	return false, batcher.Flush()
}

// attributeType names the type of an attribute's value, as a column states it.
func attributeType(attributeValue types.AttributeValue) string {
	switch attributeValue.(type) {
	case *types.AttributeValueMemberB:
		return "Binary"
	case *types.AttributeValueMemberBOOL:
		return "Boolean"
	case *types.AttributeValueMemberBS:
		return "BinarySet"
	case *types.AttributeValueMemberL:
		return "List"
	case *types.AttributeValueMemberM:
		return "Map"
	case *types.AttributeValueMemberN:
		return "Number"
	case *types.AttributeValueMemberNS:
		return "NumberSet"
	case *types.AttributeValueMemberNULL:
		return "Null"
	case *types.AttributeValueMemberS:
		return "String"
	case *types.AttributeValueMemberSS:
		return "StringSet"
	default:
		return "Unknown"
	}
}

func convertAttributeValueToValue(attributeValue types.AttributeValue) (driver.Value, error) {
	switch attributeValue := attributeValue.(type) {
	case *types.AttributeValueMemberB:
		// A binary is bytes, not text: a proto string holding one that is not
		// valid UTF-8 cannot be marshalled, so it crosses as the contract's
		// Bytes kind and reaches the caller unmangled.
		return driver.Value{Kind: driver.Bytes, Bytes: attributeValue.Value}, nil
	case *types.AttributeValueMemberBOOL:
		return driver.Value{Kind: driver.Bool, Bool: attributeValue.Value}, nil
	case *types.AttributeValueMemberBS, *types.AttributeValueMemberL, *types.AttributeValueMemberM,
		*types.AttributeValueMemberNS, *types.AttributeValueMemberSS:
		// A set, a list and a map are documents rather than scalars, so they
		// cross as their JSON text. A binary inside a document is base64, as
		// json.Marshal would render any other invalid UTF-8 as a replacement
		// character and lose it.
		document := convertAttributeValueToGoPrimitives(attributeValue)
		b, err := json.Marshal(document)
		if err != nil {
			return driver.Value{}, fmt.Errorf("failed to marshal attribute value: %w", err)
		}
		return driver.Value{Kind: driver.String, String: string(b)}, nil
	case *types.AttributeValueMemberN:
		return driver.Value{Kind: driver.String, String: attributeValue.Value}, nil
	case *types.AttributeValueMemberNULL:
		return driver.Value{Kind: driver.Null}, nil
	case *types.AttributeValueMemberS:
		return driver.Value{Kind: driver.String, String: attributeValue.Value}, nil
	}
	return driver.Value{}, fmt.Errorf("unsupported attribute value type: %T", attributeValue)
}

func convertAttributeValueToGoPrimitives(av types.AttributeValue) any {
	switch av := av.(type) {
	case *types.AttributeValueMemberB:
		return base64.StdEncoding.EncodeToString(av.Value)
	case *types.AttributeValueMemberBOOL:
		return av.Value
	case *types.AttributeValueMemberBS:
		ss := make([]string, 0, len(av.Value))
		for _, b := range av.Value {
			ss = append(ss, base64.StdEncoding.EncodeToString(b))
		}
		return ss
	case *types.AttributeValueMemberL:
		ss := make([]any, 0, len(av.Value))
		for _, v := range av.Value {
			ss = append(ss, convertAttributeValueToGoPrimitives(v))
		}
		return ss
	case *types.AttributeValueMemberM:
		m := make(map[string]any, len(av.Value))
		for k, v := range av.Value {
			m[k] = convertAttributeValueToGoPrimitives(v)
		}
		return m
	case *types.AttributeValueMemberN:
		return av.Value
	case *types.AttributeValueMemberNS:
		return av.Value
	case *types.AttributeValueMemberNULL:
		return nil
	case *types.AttributeValueMemberS:
		return av.Value
	case *types.AttributeValueMemberSS:
		return av.Value
	}
	return nil
}
