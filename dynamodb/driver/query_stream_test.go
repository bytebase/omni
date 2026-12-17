package driver

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

// streamRecorder records what a stream was told, and fails the callback it is
// asked to.
type streamRecorder struct {
	headers    []driver.ResultHeader
	batchSizes []int
	rows       [][]driver.Value
	ends       []driver.ResultEnd
	startErr   error
	rowsErr    error
	endErr     error
}

func (r *streamRecorder) OnResultStart(header driver.ResultHeader) error {
	r.headers = append(r.headers, header)
	return r.startErr
}

func (r *streamRecorder) OnRows(rows [][]driver.Value) error {
	r.batchSizes = append(r.batchSizes, len(rows))
	for _, row := range rows {
		r.rows = append(r.rows, slices.Clone(row))
	}
	return r.rowsErr
}

func (r *streamRecorder) OnResultEnd(end driver.ResultEnd) error {
	r.ends = append(r.ends, end)
	return r.endErr
}

// pagedClient answers every statement from pages, then err. Only
// ExecuteStatement is implemented.
type pagedClient struct {
	client
	pages [][]map[string]types.AttributeValue
	err   error
	calls int
}

func (c *pagedClient) ExecuteStatement(_ context.Context, request StatementRequest) (StatementAnswer, error) {
	c.calls++
	page := 0
	if request.NextToken != "" {
		page, _ = strconv.Atoi(request.NextToken)
	}
	if page >= len(c.pages) {
		return StatementAnswer{}, c.err
	}
	answer := StatementAnswer{Items: c.pages[page]}
	if page+1 < len(c.pages) || c.err != nil {
		answer.NextToken = strconv.Itoa(page + 1)
	}
	return answer, nil
}

// numberedItems is count items whose n counts up from first.
func numberedItems(first, count int) []map[string]types.AttributeValue {
	items := make([]map[string]types.AttributeValue, count)
	for i := range items {
		items[i] = map[string]types.AttributeValue{"n": &types.AttributeValueMemberN{Value: strconv.Itoa(first + i)}}
	}
	return items
}

// TestQueryStreamUnitesColumnsOverPages holds that a result's columns are the
// attributes of all its items before its first row is delivered, whichever page
// named them, and that Session.Query states the same result.
func TestQueryStreamUnitesColumnsOverPages(t *testing.T) {
	last := numberedItems(1200, 1)
	last[0]["n"] = &types.AttributeValueMemberS{Value: "1200"}
	last[0]["a"] = &types.AttributeValueMemberBOOL{Value: true}
	session := &session{driver: &Driver{client: &pagedClient{pages: [][]map[string]types.AttributeValue{
		numberedItems(1, 600), numberedItems(601, 599), last,
	}}}}

	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), session, `SELECT * FROM "t"`, driver.QueryOptions{}, stream))
	require.Equal(t, []driver.Column{{Name: "a", TypeName: "Boolean"}, {Name: "n", TypeName: "String"}}, stream.headers[0].Columns)
	require.Equal(t, []int{512, 512, 176}, stream.batchSizes)
	for i, row := range stream.rows {
		a := driver.Value{Kind: driver.Null}
		if i == 1199 {
			a = driver.Value{Kind: driver.Bool, Bool: true}
		}
		require.Equal(t, []driver.Value{a, {Kind: driver.String, String: strconv.Itoa(i + 1)}}, row)
	}

	results, err := session.Query(context.Background(), `SELECT * FROM "t"`, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, stream.headers[0].Columns, results[0].Columns)
	require.Equal(t, stream.rows, results[0].Rows)
}

// TestQueryStreamEnds holds what each end of a statement delivers, and that the
// statement after it does not run.
func TestQueryStreamEnds(t *testing.T) {
	stop, boom := errors.New("stop"), errors.New("throttled")
	for _, tc := range []struct {
		name      string
		stream    streamRecorder
		opts      driver.QueryOptions
		pageErr   error
		batches   []int
		calls     int
		err       error
		truncated bool
	}{
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, calls: 2, err: stop},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, batches: []int{512}, calls: 2, err: stop},
		{name: "OnResultEnd fails", stream: streamRecorder{endErr: stop}, batches: []int{512, 512, 176}, calls: 2, err: stop},
		{name: "a page fails", pageErr: boom, calls: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &pagedClient{pages: [][]map[string]types.AttributeValue{numberedItems(1, 600), numberedItems(601, 600)}, err: tc.pageErr}
			err := driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, `SELECT * FROM "t"; SELECT * FROM "u"`, tc.opts, &tc.stream)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.batches, tc.stream.batchSizes)
			require.Equal(t, tc.calls, c.calls)
			require.Len(t, tc.stream.headers, 1)
			if tc.err == nil {
				require.Empty(t, tc.stream.headers[0].Columns)
				require.Len(t, tc.stream.ends, 1)
				require.ErrorIs(t, tc.stream.ends[0].Err, tc.pageErr)
			}
		})
	}
}

// TestQueryStreamItemsWithoutAttributes holds that items that named no attribute
// are a result with no columns and no rows.
func TestQueryStreamItemsWithoutAttributes(t *testing.T) {
	c := &pagedClient{pages: [][]map[string]types.AttributeValue{{{}, {}}}}
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, `SELECT x FROM "t"`, driver.QueryOptions{}, stream))
	require.Empty(t, stream.headers[0].Columns)
	require.Empty(t, stream.rows)
	require.Len(t, stream.ends, 1)
	require.NoError(t, stream.ends[0].Err)
}
