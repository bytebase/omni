package driver

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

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

// answeringClient answers a request with the JSON its route names, and 404 for
// any other.
type answeringClient struct {
	answers map[string]string
	routes  []string
}

func (c *answeringClient) Do(_ context.Context, _, route string, _ []byte) (*http.Response, error) {
	c.routes = append(c.routes, route)
	body, ok := c.answers[route]
	status := http.StatusOK
	if !ok {
		status, body = http.StatusNotFound, `{"error":"no such index"}`
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

// TestQueryStreamDeliversEachAnswer holds that each request's answer is
// delivered before the next request is sent, that a refused request ends the
// script, and that Session.Query states the same results.
func TestQueryStreamDeliversEachAnswer(t *testing.T) {
	const script = "GET /a/_doc/1\n\nGET /_cat/x?format=json\n\nGET /missing\n\nGET /a/_doc/1"
	answers := map[string]string{
		"/a/_doc/1":           `{"found":true,"_id":"1"}`,
		"/_cat/x?format=json": `[{"i":"a"}]`,
	}
	c := &answeringClient{answers: answers}
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, script, driver.QueryOptions{}, stream))
	require.Equal(t, []string{"/a/_doc/1", "/_cat/x?format=json", "/missing"}, c.routes)
	require.Len(t, stream.headers, 3)
	require.Equal(t, []driver.Column{{Name: "_id"}, {Name: "found"}}, stream.headers[0].Columns)
	require.Equal(t, []driver.Column{{Name: "result"}}, stream.headers[1].Columns)
	require.Empty(t, stream.headers[2].Columns)
	require.Equal(t, [][]driver.Value{
		{{Kind: driver.String, String: `"1"`}, {Kind: driver.String, String: "true"}},
		{{Kind: driver.String, String: `[{"i":"a"}]`}},
	}, stream.rows)
	require.Len(t, stream.ends, 3)
	var refused *ResponseError
	require.ErrorAs(t, stream.ends[2].Err, &refused)

	results, err := (&session{driver: &Driver{client: c}}).Query(context.Background(), script, driver.QueryOptions{})
	require.NoError(t, err)
	require.Len(t, results, 3)
	for i, result := range results {
		require.Equal(t, i, stream.headers[i].StatementIndex)
		require.Equal(t, stream.headers[i].Statement, result.Statement)
		require.Equal(t, stream.headers[i].Columns, result.Columns)
	}
	require.Equal(t, stream.rows, append(results[0].Rows, results[1].Rows...))
}

// TestQueryStreamCallbackAbort holds that a callback's error is the call's, and
// that no request after the one it refused is sent.
func TestQueryStreamCallbackAbort(t *testing.T) {
	stop := errors.New("stop")
	for _, stream := range []*streamRecorder{{startErr: stop}, {rowsErr: stop}, {endErr: stop}} {
		c := &answeringClient{answers: map[string]string{"/a": `{"x":1}`}}
		err := driver.QueryStream(context.Background(), &session{driver: &Driver{client: c}}, "GET /a\n\nGET /a", driver.QueryOptions{}, stream)
		require.ErrorIs(t, err, stop)
		require.Len(t, c.routes, 1)
	}
}
