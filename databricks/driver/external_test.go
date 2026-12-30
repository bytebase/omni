package driver

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	sdkconfig "github.com/databricks/databricks-sdk-go/config"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

const (
	fakeToken       = "dapi-workspace-token"
	fakeStorageHost = "bucket.storage.invalid"
	fakeSignature   = "presigned-secret"
)

// largeWorkspace is a workspace whose statements' results are over the INLINE
// limit, and the cloud storage it links to. Each link answers one generation of
// a chunk: asking for the chunk again makes the link before it stale.
type largeWorkspace struct {
	t       *testing.T
	columns []dbsql.ColumnInfo
	chunks  [][][]*string
	// total is the row count the manifest states, and truncated its flag.
	total     int
	truncated bool
	// expire is how many of a chunk's links are refused before one works.
	expire map[int]int
	// unlinked is a chunk the workspace states no link to.
	unlinked int
	// storage, when set, answers for the storage host.
	storage func(r *http.Request, chunk int) (*http.Response, error)

	// events are the exchanges in order: the disposition of a statement, "link
	// N" for a new link and "get N" for a download.
	events     []string
	requests   []statementRequest
	generation map[int]int
}

func newLargeWorkspace(t *testing.T, columns []dbsql.ColumnInfo, chunks ...[][]*string) *largeWorkspace {
	w := &largeWorkspace{t: t, columns: columns, chunks: chunks, expire: map[int]int{}, unlinked: -1, generation: map[int]int{}}
	for _, rows := range chunks {
		w.total += len(rows)
	}
	return w
}

func (w *largeWorkspace) link(chunk int) *resultData {
	if chunk == w.unlinked || chunk >= len(w.chunks) {
		return &resultData{}
	}
	w.generation[chunk]++
	link := dbsql.ExternalLink{
		ChunkIndex:   chunk,
		ExternalLink: fmt.Sprintf("https://%s/%d?generation=%d&X-Amz-Signature=%s", fakeStorageHost, chunk, w.generation[chunk], fakeSignature),
		HttpHeaders:  map[string]string{"X-Decryption-Key": "key"},
	}
	if chunk+1 < len(w.chunks) {
		link.NextChunkIndex = chunk + 1
	}
	return &resultData{ExternalLinks: []dbsql.ExternalLink{link}}
}

func (w *largeWorkspace) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host == fakeStorageHost {
		return w.download(r)
	}
	require.Equal(w.t, "Bearer "+fakeToken, r.Header.Get("Authorization"))
	if _, index, ok := strings.Cut(r.URL.Path, "/result/chunks/"); ok {
		w.events = append(w.events, "link "+index)
		chunk, err := strconv.Atoi(index)
		require.NoError(w.t, err)
		return jsonResponse(r, http.StatusOK, w.link(chunk))
	}
	var request statementRequest
	require.NoError(w.t, json.NewDecoder(r.Body).Decode(&request))
	w.requests = append(w.requests, request)
	if request.Disposition != dbsql.DispositionExternalLinks {
		w.events = append(w.events, "inline")
		return jsonResponse(r, http.StatusOK, statementResponse{StatementID: "inline", Status: &dbsql.StatementStatus{
			State: dbsql.StatementStateFailed,
			Error: &dbsql.ServiceError{ErrorCode: dbsql.ServiceErrorCodeBadRequest, Message: "Inline byte limit exceeded. Statements executed with disposition=INLINE can have a result size of at most 26214400 bytes. Please execute the statement with disposition=EXTERNAL_LINKS"},
		}})
	}
	w.events = append(w.events, "external")
	return jsonResponse(r, http.StatusOK, statementResponse{
		StatementID: "external",
		Status:      &dbsql.StatementStatus{State: dbsql.StatementStateSucceeded},
		Manifest: &dbsql.ResultManifest{
			Schema:          &dbsql.ResultSchema{Columns: w.columns},
			TotalChunkCount: len(w.chunks),
			TotalRowCount:   int64(w.total),
			Truncated:       w.truncated,
		},
		Result: w.link(0),
	})
}

// download answers for the storage host, which must never see the workspace's
// token.
func (w *largeWorkspace) download(r *http.Request) (*http.Response, error) {
	require.Equal(w.t, http.MethodGet, r.Method)
	require.Empty(w.t, r.Header.Get("Authorization"))
	for key, values := range r.Header {
		require.NotContains(w.t, strings.Join(values, " "), fakeToken, key)
	}
	require.Equal(w.t, "key", r.Header.Get("X-Decryption-Key"))
	chunk, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/"))
	require.NoError(w.t, err)
	w.events = append(w.events, "get "+strconv.Itoa(chunk))
	if w.storage != nil {
		return w.storage(r, chunk)
	}
	generation, err := strconv.Atoi(r.URL.Query().Get("generation"))
	require.NoError(w.t, err)
	if generation != w.generation[chunk] || generation <= w.expire[chunk] {
		return textResponse(r, http.StatusForbidden, `<?xml version="1.0"?><Error><Code>AccessDenied</Code><Message>Request has expired</Message><Signature>`+fakeSignature+`</Signature></Error>`), nil
	}
	return jsonResponse(r, http.StatusOK, w.chunks[chunk])
}

func textResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status, Status: http.StatusText(status), Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(body)), Request: r,
	}
}

func openLargeDriver(t *testing.T, w *largeWorkspace) *Driver {
	t.Helper()
	client, err := databricks.NewWorkspaceClient(&databricks.Config{
		Host: "https://workspace.invalid", Token: fakeToken, HTTPTransport: w,
		HostMetadataResolver: func(context.Context, string) (*sdkconfig.HostMetadata, error) { return nil, nil },
	})
	require.NoError(t, err)
	return &Driver{client: client, warehouseID: "w", catalog: "c", storage: &storage{
		transport: func(host string) (http.RoundTripper, error) {
			require.Equal(t, fakeStorageHost, host)
			return w, nil
		},
	}}
}

// eventStream notes each batch among the workspace's events.
type eventStream struct {
	streamRecorder
	w *largeWorkspace
}

func (s *eventStream) OnRows(rows [][]driver.Value) error {
	s.w.events = append(s.w.events, "rows "+strconv.Itoa(len(rows)))
	return s.streamRecorder.OnRows(rows)
}

func streamLarge(t *testing.T, w *largeWorkspace, script string, opts driver.QueryOptions, stream *eventStream) error {
	t.Helper()
	session, err := openLargeDriver(t, w).Session(context.Background())
	require.NoError(t, err)
	stream.w = w
	return driver.QueryStream(context.Background(), session, script, opts, stream)
}

// TestExternalStreamReadsAChunkAtATime holds that a result over the inline limit
// is asked for again with external links, that a chunk's link and rows are
// asked for only when the chunk before it is delivered, and that a call that
// ends early asks for nothing more.
func TestExternalStreamReadsAChunkAtATime(t *testing.T) {
	stop := errors.New("stop")
	for _, tc := range []struct {
		name      string
		stream    streamRecorder
		opts      driver.QueryOptions
		events    []string
		err       error
		truncated bool
	}{
		{name: "the result ends", events: []string{"inline", "external", "get 0", "rows 512", "link 1", "get 1", "rows 512", "link 2", "get 2", "rows 512"}},
		{name: "OnResultStart fails", stream: streamRecorder{startErr: stop}, err: stop, events: []string{"inline", "external", "get 0"}},
		{name: "OnRows fails", stream: streamRecorder{rowsErr: stop}, err: stop, events: []string{"inline", "external", "get 0", "rows 512"}},
		{name: "the byte cap ends it", opts: driver.QueryOptions{MaxResultBytes: 1}, truncated: true, events: []string{"inline", "external", "get 0", "rows 1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newLargeWorkspace(t, idColumn, idRows(1, 512), idRows(513, 512), idRows(1025, 512))
			stream := &eventStream{streamRecorder: tc.stream}
			require.ErrorIs(t, streamLarge(t, w, "SELECT id FROM t", tc.opts, stream), tc.err)
			require.Equal(t, tc.events, w.events)
			for i, row := range stream.rows {
				require.Equal(t, []driver.Value{{Kind: driver.Int32, Int64: int64(i + 1)}}, row)
			}
			if tc.err == nil {
				require.Len(t, stream.headers, 1)
				require.NoError(t, stream.ends[0].Err)
				require.Equal(t, tc.truncated, stream.ends[0].Truncated)
			}
		})
	}
}

// TestQueryStreamOverInlineLimit streams 40 MB from the warehouse, which fails
// INLINE and takes two chunks of cloud storage.
func TestQueryStreamOverInlineLimit(t *testing.T) {
	ctx := context.Background()
	session, err := openTape(t).Session(ctx)
	require.NoError(t, err)
	stream := &streamRecorder{}
	require.NoError(t, driver.QueryStream(ctx, session, "SELECT id, repeat('x', 1000) AS s FROM range(0, 40000) ORDER BY id", driver.QueryOptions{}, stream))
	require.Len(t, stream.ends, 1)
	require.NoError(t, stream.ends[0].Err)
	require.False(t, stream.ends[0].Truncated)
	require.Equal(t, []driver.Column{{Name: "id", TypeName: "LONG"}, {Name: "s", TypeName: "STRING"}}, stream.headers[0].Columns)
	require.Len(t, stream.rows, 40000)
	text := strings.Repeat("x", 1000)
	for i, row := range stream.rows {
		if row[0].Kind != driver.Int64 || row[0].Int64 != int64(i) || row[1].Kind != driver.String || row[1].String != text {
			t.Fatalf("row %d = %+v", i, row)
		}
	}
}

// heapStream keeps no row and measures the live heap at each batch.
type heapStream struct {
	rows int
	peak uint64
	end  driver.ResultEnd
}

func (*heapStream) OnResultStart(driver.ResultHeader) error { return nil }

func (s *heapStream) OnRows(rows [][]driver.Value) error {
	s.rows += len(rows)
	s.peak = max(s.peak, liveHeap())
	return nil
}

func (s *heapStream) OnResultEnd(end driver.ResultEnd) error {
	s.end = end
	return nil
}

func liveHeap() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// TestExternalStreamHoldsOneChunk streams 40 MiB in 4 MiB chunks, and holds the
// live heap to what two chunks take.
func TestExternalStreamHoldsOneChunk(t *testing.T) {
	const chunks, rowsPerChunk = 10, 4096
	w := newLargeWorkspace(t, []dbsql.ColumnInfo{{Name: "s", TypeName: dbsql.ColumnInfoTypeNameString}}, make([][][]*string, chunks)...)
	w.total = chunks * rowsPerChunk
	row := `["` + strings.Repeat("x", 1024) + `"]`
	w.storage = func(r *http.Request, _ int) (*http.Response, error) {
		return textResponse(r, http.StatusOK, "["+strings.Repeat(row+",", rowsPerChunk-1)+row+"]"), nil
	}
	session, err := openLargeDriver(t, w).Session(context.Background())
	require.NoError(t, err)
	before := liveHeap()
	stream := &heapStream{}
	require.NoError(t, driver.QueryStream(context.Background(), session, "SELECT s FROM t", driver.QueryOptions{}, stream))
	require.NoError(t, stream.end.Err)
	require.Equal(t, chunks*rowsPerChunk, stream.rows)
	require.Less(t, int64(stream.peak)-int64(before), int64(8<<20))
}

// TestExternalRequestRepeatsTheStatement holds that the second request differs
// from the first by its disposition and format only.
func TestExternalRequestRepeatsTheStatement(t *testing.T) {
	w := newLargeWorkspace(t, idColumn, idRows(1, 2))
	w.truncated, w.total = true, 5
	stream := &eventStream{}
	require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{Limit: 2, Schema: "s"}, stream))
	want := statementRequest{Statement: "SELECT id FROM t", WarehouseID: "w", Catalog: "c", Schema: "s", RowLimit: 2}
	require.Len(t, w.requests, 2)
	require.Equal(t, want, w.requests[0])
	want.Disposition, want.Format = dbsql.DispositionExternalLinks, dbsql.FormatJsonArray
	require.Equal(t, want, w.requests[1])
	require.NoError(t, stream.ends[0].Err)
	require.True(t, stream.ends[0].Truncated)
}

// TestExternalValuesMatchInline decodes the same cells through both
// dispositions, JSON null and the empty string among them.
func TestExternalValuesMatchInline(t *testing.T) {
	var columns []dbsql.ColumnInfo
	for _, name := range []dbsql.ColumnInfoTypeName{
		dbsql.ColumnInfoTypeNameInt, dbsql.ColumnInfoTypeNameString, dbsql.ColumnInfoTypeNameDecimal,
		dbsql.ColumnInfoTypeNameBoolean, dbsql.ColumnInfoTypeNameBinary, dbsql.ColumnInfoTypeNameDouble,
	} {
		columns = append(columns, dbsql.ColumnInfo{Name: strings.ToLower(string(name)), TypeName: name})
	}
	const answer = `[["1","a\"é\n","1.50","true","AQI=","2.5"],[null,null,null,null,null,null],[null,"",null,null,"",null]]`
	var rows [][]*string
	require.NoError(t, json.Unmarshal([]byte(answer), &rows))

	inline, err := openFakeSession(t, newFakeWorkspace(columns, rows)).Query(context.Background(), "SELECT * FROM t", driver.QueryOptions{})
	require.NoError(t, err)

	w := newLargeWorkspace(t, columns, rows)
	w.storage = func(r *http.Request, _ int) (*http.Response, error) {
		return textResponse(r, http.StatusOK, answer), nil
	}
	session, err := openLargeDriver(t, w).Session(context.Background())
	require.NoError(t, err)
	external, err := session.Query(context.Background(), "SELECT * FROM t", driver.QueryOptions{})
	require.NoError(t, err)

	require.NoError(t, external[0].Err)
	require.Len(t, external[0].Rows, 3)
	require.Equal(t, inline[0].Columns, external[0].Columns)
	require.Equal(t, inline[0].Rows, external[0].Rows)
}

// TestExternalExpiredLink holds that a refused link is replaced, and that a
// storage that keeps refusing fails the statement without stating the link.
func TestExternalExpiredLink(t *testing.T) {
	t.Run("a new link is asked for", func(t *testing.T) {
		w := newLargeWorkspace(t, idColumn, idRows(1, 2), idRows(3, 2))
		w.expire[0], w.expire[1] = 1, 1
		stream := &eventStream{}
		require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{}, stream))
		require.NoError(t, stream.ends[0].Err)
		require.Len(t, stream.rows, 4)
		require.Equal(t, []string{"inline", "external", "get 0", "link 0", "get 0", "link 1", "get 1", "link 1", "get 1", "rows 4"}, w.events)
	})

	t.Run("a download that breaks is repeated whole", func(t *testing.T) {
		w := newLargeWorkspace(t, idColumn, idRows(1, 2))
		broken := true
		w.storage = func(r *http.Request, _ int) (*http.Response, error) {
			if broken {
				broken = false
				return textResponse(r, http.StatusOK, `[["1"],["`), nil
			}
			return textResponse(r, http.StatusOK, `[["1"],["2"]]`), nil
		}
		stream := &eventStream{}
		require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{}, stream))
		require.NoError(t, stream.ends[0].Err)
		require.Len(t, stream.rows, 2)
	})

	for _, tc := range []struct {
		name    string
		storage func(r *http.Request, chunk int) (*http.Response, error)
		want    string
	}{
		{name: "refused", want: "cloud storage bucket.storage.invalid answered 403 AccessDenied"},
		{name: "unreachable", want: "cloud storage bucket.storage.invalid: no route", storage: func(*http.Request, int) (*http.Response, error) {
			return nil, errors.New("no route")
		}},
		{name: "refused by Databricks' own storage", want: "cloud storage bucket.storage.invalid answered 400 BAD_REQUEST", storage: func(r *http.Request, _ int) (*http.Response, error) {
			return textResponse(r, http.StatusBadRequest, `{"error_code":"BAD_REQUEST","message":"The signature `+fakeSignature+` is invalid"}`), nil
		}},
		{name: "redirected", want: "cloud storage bucket.storage.invalid answered 307", storage: func(r *http.Request, _ int) (*http.Response, error) {
			response := textResponse(r, http.StatusTemporaryRedirect, "")
			response.Header.Set("Location", "https://elsewhere.invalid/")
			return response, nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newLargeWorkspace(t, idColumn, idRows(1, 2))
			w.storage, w.expire[0] = tc.storage, storageAttempts
			stream := &eventStream{}
			require.NoError(t, streamLarge(t, w, "SELECT id FROM t; SELECT 2", driver.QueryOptions{}, stream))
			require.Len(t, stream.ends, 1)
			require.ErrorContains(t, stream.ends[0].Err, tc.want)
			require.NotContains(t, stream.ends[0].Err.Error(), fakeSignature)
			require.Empty(t, stream.rows)
			require.Equal(t, []string{"inline", "external", "get 0", "link 0", "get 0", "link 0", "get 0"}, w.events)
		})
	}
}

// TestExternalResultIsWhole holds that a result missing rows is an error.
func TestExternalResultIsWhole(t *testing.T) {
	t.Run("no link to a chunk", func(t *testing.T) {
		w := newLargeWorkspace(t, idColumn, idRows(1, 2), idRows(3, 2))
		w.unlinked = 1
		stream := &eventStream{}
		require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{}, stream))
		require.ErrorContains(t, stream.ends[0].Err, "no link to result chunk 1")
	})
	t.Run("fewer rows than the manifest states", func(t *testing.T) {
		w := newLargeWorkspace(t, idColumn, idRows(1, 2))
		w.total = 3
		stream := &eventStream{}
		require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{}, stream))
		require.EqualError(t, stream.ends[0].Err, "the result ended after 2 of 3 rows")
	})
	t.Run("no rows", func(t *testing.T) {
		w := newLargeWorkspace(t, idColumn)
		stream := &eventStream{}
		require.NoError(t, streamLarge(t, w, "SELECT id FROM t", driver.QueryOptions{}, stream))
		require.NoError(t, stream.ends[0].Err)
		require.Empty(t, stream.rows)
	})
}

// TestExternalCancelStopsTheDownload holds that a canceled call neither waits
// nor asks for another link.
func TestExternalCancelStopsTheDownload(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	w := newLargeWorkspace(t, idColumn, idRows(1, 2))
	w.storage = func(r *http.Request, _ int) (*http.Response, error) {
		cancel()
		return nil, r.Context().Err()
	}
	session, err := openLargeDriver(t, w).Session(ctx)
	require.NoError(t, err)
	results, err := session.Query(ctx, "SELECT id FROM t", driver.QueryOptions{})
	require.NoError(t, err)
	require.ErrorIs(t, results[0].Err, context.Canceled)
	require.Equal(t, []string{"inline", "external", "get 0"}, w.events)
}

// TestInlineLimitRunsAWriteOnce holds that only a statement judged read-only
// runs again.
func TestInlineLimitRunsAWriteOnce(t *testing.T) {
	for _, statement := range []string{
		"INSERT INTO t SELECT 1",
		"WITH c AS (SELECT 1) INSERT INTO t SELECT * FROM c",
		"FROM s INSERT INTO t SELECT *",
		"CALL p()",
		"EXPLAIN ANALYZE SELECT 1",
		"SELECT TRANSFORM (a) USING 'script' FROM t",
		"not a statement",
	} {
		t.Run(statement, func(t *testing.T) {
			w := newLargeWorkspace(t, idColumn, idRows(1, 2))
			stream := &eventStream{}
			require.NoError(t, streamLarge(t, w, statement, driver.QueryOptions{}, stream))
			require.ErrorContains(t, stream.ends[0].Err, inlineLimitExceeded)
			require.Equal(t, []string{"inline"}, w.events)
		})
	}

	// Execute discards a query's rows, so it does not fetch them either.
	w := newLargeWorkspace(t, idColumn, idRows(1, 2))
	_, err := openLargeDriver(t, w).Execute(context.Background(), "SELECT id FROM t", driver.ExecuteOptions{})
	require.ErrorContains(t, err, inlineLimitExceeded)
	require.Equal(t, []string{"inline"}, w.events)
}

// TestStatementsOfTheDriverPassTheInlineLimit holds that what a sync asks is
// read from cloud storage when it is over the limit.
func TestStatementsOfTheDriverPassTheInlineLimit(t *testing.T) {
	for _, statement := range []string{
		"SHOW TABLE EXTENDED IN `c`.`s` LIKE 'a|b'",
		"SHOW CREATE TABLE `c`.`s`.`a`",
		"SELECT table_schema FROM `c`.`information_schema`.`table_constraints` ORDER BY ALL",
	} {
		t.Run(statement, func(t *testing.T) {
			w := newLargeWorkspace(t, idColumn, idRows(1, 2), idRows(3, 1))
			result, err := openLargeDriver(t, w).queryStatement(context.Background(), statement)
			require.NoError(t, err)
			require.Len(t, result.Rows, 3)
			require.Equal(t, []string{"inline", "external", "get 0", "link 1", "get 1"}, w.events)
		})
	}
}

// TestStorageUsesTheCallersConnection downloads through Config.Dial and
// Config.TLS over a real connection, asking TLS for the storage's own host once.
func TestStorageUsesTheCallersConnection(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the storage request carries an Authorization header")
		}
		_, _ = io.WriteString(w, `[["1"],[null]]`)
	}))
	defer server.Close()

	var dialed, asked []string
	s := newStorage(driver.Config{
		Password: fakeToken,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialed = append(dialed, address)
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
		TLS: func(host string) (*tls.Config, error) {
			asked = append(asked, host)
			config := server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
			config.ServerName = "example.com"
			return config, nil
		},
	})
	defer s.close()
	for range 2 {
		rows, err := s.fetch(context.Background(), dbsql.ExternalLink{ExternalLink: "https://" + fakeStorageHost + "/0?sig=" + fakeSignature})
		require.NoError(t, err)
		require.Equal(t, [][]*string{cells("1"), {nil}}, rows)
	}
	require.Equal(t, []string{fakeStorageHost + ":443"}, dialed)
	require.Equal(t, []string{fakeStorageHost}, asked)

	for _, link := range []string{"http://" + fakeStorageHost + "/0?sig=" + fakeSignature, "", "https://%zz?" + fakeSignature} {
		_, err := s.fetch(context.Background(), dbsql.ExternalLink{ExternalLink: link})
		require.EqualError(t, err, "the result link is not an https URL")
	}
}
