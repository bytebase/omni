// Package testcontainer is how databricks' driver tests reach a workspace:
// through a tape (enginetest/tape) that replays a pinned workspace's answers,
// or, in a recording (OMNI_RECORD=1), through the workspace itself. A replay
// starts nothing and needs no credentials.
//
// Databricks is an account service, so no container stands in for it. The
// tape sits at the Databricks SDK's HTTP transport: a request is its method,
// its route and its body, and an answer is its status, its content type and
// its body. The Authorization header is never recorded, and the host and
// token stay with the live client. A recording reads DATABRICKS_HOST and
// DATABRICKS_TOKEN from the environment; neither is written down.
//
// A result left in cloud storage is named by a presigned URL, which is a
// credential. The driver and the tape see a numbered stand-in under StorageHost
// instead, and only the live side knows the URL and headers it stands for.
//
// An answer is narrowed to what the driver reads. Catalogs, schemas and tables
// keep their names and the table fields the sync maps; statement answers keep
// their columns, rows and state. Listings are sorted, and every value the
// service makes up that survives narrowing is replaced by the tape's stand-in:
// the statement ID, which names a later poll. Without that, two recordings of
// one workspace would not write the same bytes.
package testcontainer

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go"
	sdkconfig "github.com/databricks/databricks-sdk-go/config"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/tape"
)

// Pins is databricks/testdata/pins.tsv.
var Pins = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "pins.tsv")
}()

// Driver is the pin row of the workspace the driver's tapes were recorded on.
const Driver = "driver"

// WarehouseID and Catalog are the SQL warehouse and catalog the tapes were
// recorded against, and the ones the pinned workspace's pin row names. The
// tests construct a driver with them instead of reading a DSN, so a replay
// needs no environment.
const (
	WarehouseID = "45847ad2fbd0b316"
	Catalog     = "workspace"
)

// StorageHost is the host of the stand-ins for the service's presigned URLs.
const StorageHost = "storage.invalid"

// Server is the tape server the driver's recordings are written to.
var Server = &tape.Server{Pins: Pins, Codec: codec{}}

type codec struct{}

func (codec) EncodeError(error) (string, bool) { return "", false }

func (codec) DecodeError(text string) error { return fmt.Errorf("%s", text) } //nolint:revive // an answer's text, not a cause to wrap

// madeUp matches the statement IDs the service makes up, which name a later
// poll. The narrowed answers carry no other UUID.
var madeUp = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// expressionID matches the number Spark gives an expression in a plan, which
// changes between runs even when the plan does not.
var expressionID = regexp.MustCompile(`#[0-9]+`)

func (codec) MadeUp() *regexp.Regexp { return madeUp }

func (codec) StandIn(_ string, n int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012x", n)
}

// Open returns t's workspace client: a replay of its tape, or, in a recording,
// the pinned workspace with every HTTP exchange written down. The client's
// token is a placeholder because the tape never reaches the service; the live
// transport reads the real host and token from the environment.
func Open(t testing.TB) *databricks.WorkspaceClient {
	t.Helper()
	pin, err := enginetest.LoadPin(Pins, Driver)
	if err != nil {
		t.Fatalf("testcontainer: %v", err)
	}
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatalf("testcontainer: %v", err)
	}
	rate := 0 // the SDK's own, 15 a second
	if mode == enginetest.ModeReplay {
		rate = 1 << 20
	}
	links := &links{}
	client, err := databricks.NewWorkspaceClient(&databricks.Config{
		Host:  "https://" + pin.Image,
		Token: "omni-tape",

		RateLimitPerSecond: rate,
		HTTPTransport: &transport{tape: tape.OpenRaw(t, Server, Driver, func(request string) (string, error) {
			return live(t, pin, links, request)
		})},
		HostMetadataResolver: func(context.Context, string) (*sdkconfig.HostMetadata, error) {
			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("testcontainer: create workspace client: %v", err)
	}
	return client
}

// links are the presigned URLs a recording was given, in order. The tape's
// transport asks the live side one request at a time.
type links struct {
	real []externalLink
}

// standIn keeps link and returns the URL that stands for it.
func (l *links) standIn(link externalLink) string {
	l.real = append(l.real, link)
	return fmt.Sprintf("https://%s/%d", StorageHost, len(l.real))
}

// download asks cloud storage for what the stand-in route names, without the
// workspace's token. No error it returns holds the presigned URL.
func (l *links) download(route string) ([]byte, error) {
	for i, link := range l.real {
		if route != fmt.Sprintf("https://%s/%d", StorageHost, i+1) {
			continue
		}
		req, err := http.NewRequest(http.MethodGet, link.ExternalLink, nil)
		if err != nil {
			return nil, fmt.Errorf("testcontainer: %s stands for no URL", route)
		}
		for key, value := range link.HTTPHeaders {
			req.Header.Set(key, value)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("testcontainer: the download of %s failed", route)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("testcontainer: the download of %s answered %d", route, resp.StatusCode)
		}
		return io.ReadAll(resp.Body)
	}
	return nil, fmt.Errorf("testcontainer: no link stands behind %s", route)
}

// request is one exchange as a tape holds it. The route is the path and query
// the SDK wrote, without the workspace host or the request's credentials, or
// the whole stand-in URL of a cloud storage download.
type request struct {
	Method string `json:"method"`
	Route  string `json:"route"`
	Body   string `json:"body,omitempty"`
}

func (r request) text() (string, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// answer is one exchange's answer as a tape holds it: what the service sent,
// with nothing of the connection it sent it over.
type answer struct {
	Status      int    `json:"status"`
	ContentType string `json:"contentType,omitempty"`
	Body        string `json:"body,omitempty"`
	// Gzip is the body of a cloud storage download, compressed because it
	// holds up to 25 MB.
	Gzip []byte `json:"gzip,omitempty"`
}

// content is the answer's body.
func (a answer) content() (io.ReadCloser, error) {
	if a.Gzip == nil {
		return io.NopCloser(strings.NewReader(a.Body)), nil
	}
	return gzip.NewReader(bytes.NewReader(a.Gzip))
}

func compress(body []byte) ([]byte, error) {
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := w.Write(body); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// transport answers the SDK's HTTP exchange from the tape. A recording sends
// the request to the workspace and narrows the answer before the tape holds
// it.
type transport struct {
	tape *tape.Raw
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		_ = r.Body.Close()
	}
	route := r.URL.RequestURI()
	if r.URL.Host == StorageHost {
		if r.Header.Get("Authorization") != "" {
			return nil, errors.New("testcontainer: a cloud storage request carries an Authorization header")
		}
		route = r.URL.String()
	}
	text, err := request{Method: r.Method, Route: route, Body: string(body)}.text()
	if err != nil {
		return nil, err
	}
	answered, err := t.tape.Do(text)
	if err != nil {
		return nil, err
	}
	var a answer
	if err := json.Unmarshal([]byte(answered), &a); err != nil {
		return nil, fmt.Errorf("testcontainer: unreadable answer to %s: %w", text, err)
	}
	content, err := a.content()
	if err != nil {
		return nil, fmt.Errorf("testcontainer: unreadable answer to %s: %w", text, err)
	}
	header := http.Header{}
	if a.ContentType != "" {
		header.Set("Content-Type", a.ContentType)
	}
	return &http.Response{
		StatusCode: a.Status,
		Status:     fmt.Sprintf("%d %s", a.Status, http.StatusText(a.Status)),
		Header:     header,
		Body:       content,
		Request:    r,
	}, nil
}

// credentials reads a recording's host and token from the environment. It
// refuses a host other than the pin's, so a recording cannot write answers
// under the wrong pin.
func credentials(t testing.TB, pin enginetest.Pin) (host, token string) {
	t.Helper()
	host = strings.TrimRight(strings.TrimSpace(os.Getenv("DATABRICKS_HOST")), "/")
	host = strings.TrimPrefix(host, "https://")
	token = strings.TrimSpace(os.Getenv("DATABRICKS_TOKEN"))
	if host == "" || token == "" {
		t.Fatalf("testcontainer: recording needs DATABRICKS_HOST and DATABRICKS_TOKEN")
	}
	if host != pin.Image {
		t.Fatalf("testcontainer: DATABRICKS_HOST names %q, but pins.tsv pins %q", host, pin.Image)
	}
	return host, token
}

// live answers one request from the pinned workspace.
func live(t testing.TB, pin enginetest.Pin, links *links, text string) (string, error) {
	t.Helper()
	var req request
	if err := json.Unmarshal([]byte(text), &req); err != nil {
		return "", fmt.Errorf("testcontainer: unreadable request %q: %w", text, err)
	}
	if strings.HasPrefix(req.Route, "https://"+StorageHost+"/") {
		body, err := links.download(req.Route)
		if err != nil {
			return "", err
		}
		compressed, err := compress(body)
		if err != nil {
			return "", err
		}
		b, err := json.Marshal(answer{Status: http.StatusOK, Gzip: compressed})
		return string(b), err
	}
	host, token := credentials(t, pin)
	resp, body, err := ask(host, token, req)
	if err != nil {
		return "", err
	}
	// How often a slow statement is asked about varies, so a tape holds its end
	// only.
	for strings.HasPrefix(req.Route, "/api/2.0/sql/statements") {
		var running statementAnswer
		if json.Unmarshal(body, &running) != nil || running.Status == nil || (running.Status.State != "PENDING" && running.Status.State != "RUNNING") {
			break
		}
		time.Sleep(time.Second)
		resp, body, err = ask(host, token, request{Method: http.MethodGet, Route: "/api/2.0/sql/statements/" + running.StatementID})
		if err != nil {
			return "", err
		}
	}
	if isScript(req) {
		body = madeUp.ReplaceAll(body, nil)
	}
	contentType := resp.Header.Get("Content-Type")
	body, contentType = narrow(links, req.Route, contentType, body, resp.StatusCode)
	if bytes.Count(body, []byte(`"external_link"`)) != bytes.Count(body, []byte(`"external_link":"https://`+StorageHost+`/`)) {
		return "", fmt.Errorf("testcontainer: the answer to %s still holds a presigned URL", req.Route)
	}
	if bytes.Contains(body, []byte("__unitystorage")) {
		return "", fmt.Errorf("testcontainer: the answer to %s holds a storage path of the account: %s", req.Route, req.Body)
	}
	b, err := json.Marshal(answer{Status: resp.StatusCode, ContentType: contentType, Body: string(body)})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// isScript reports whether a request runs a BEGIN ... END script. Its answer is
// one row that no later request asks for, so a tape leaves out the statement's
// ID: stand-ins are numbered as answers arrive, and scripts can run at once.
func isScript(req request) bool {
	var body struct {
		Statement string `json:"statement"`
	}
	return json.Unmarshal([]byte(req.Body), &body) == nil && strings.HasPrefix(body.Statement, "BEGIN\n")
}

// ask sends one request to the workspace and reads the whole answer.
func ask(host, token string, req request) (*http.Response, []byte, error) {
	httpReq, err := http.NewRequest(req.Method, "https://"+host+req.Route, strings.NewReader(req.Body))
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	return resp, body, err
}

// narrow keeps what the driver reads of an answer, in one order. A service
// answer that fails is kept to its status's error code and message; the rest
// of the body names the request that failed.
func narrow(links *links, route, contentType string, body []byte, status int) ([]byte, string) {
	path, _, _ := strings.Cut(route, "?")
	if !strings.Contains(contentType, "application/json") {
		return body, contentType
	}
	if status < 200 || status >= 300 {
		var failure struct {
			ErrorCode string `json:"error_code,omitempty"`
			Message   string `json:"message,omitempty"`
		}
		if err := json.Unmarshal(body, &failure); err != nil {
			return body, contentType
		}
		narrowed, err := json.Marshal(failure)
		if err != nil {
			return body, contentType
		}
		return narrowed, "application/json"
	}

	switch {
	case strings.Contains(path, "/result/chunks/"):
		narrowed, ok := narrowResultChunk(links, body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.0/sql/statements", strings.HasPrefix(path, "/api/2.0/sql/statements/"):
		narrowed, ok := narrowStatement(links, body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.1/unity-catalog/catalogs":
		narrowed, ok := narrowCatalogs(body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.1/unity-catalog/schemas":
		narrowed, ok := narrowSchemas(body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.1/unity-catalog/tables":
		narrowed, ok := narrowTables(body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.1/unity-catalog/functions":
		narrowed, ok := narrowRoutines(body)
		if ok {
			return narrowed, "application/json"
		}
	case strings.HasPrefix(path, "/api/2.1/unity-catalog/functions/"):
		narrowed, ok := narrowRoutine(body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.0/sql/sessions", strings.HasPrefix(path, "/api/2.0/sql/sessions/"):
		narrowed, ok := narrowSession(body)
		if ok {
			return narrowed, "application/json"
		}
	case path == "/api/2.0/workspace/list":
		narrowed, ok := narrowWorkspaceList(body)
		if ok {
			return narrowed, "application/json"
		}
	}
	return body, contentType
}

// statementAnswer is a statement answer as a tape holds it.
type statementAnswer struct {
	StatementID string           `json:"statement_id,omitempty"`
	Status      *statementStatus `json:"status,omitempty"`
	Manifest    *manifest        `json:"manifest,omitempty"`
	Result      *result          `json:"result,omitempty"`
}

type statementStatus struct {
	State    string          `json:"state,omitempty"`
	Error    *statementError `json:"error,omitempty"`
	SQLState string          `json:"sql_state,omitempty"`
}

type statementError struct {
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type manifest struct {
	Format    string  `json:"format,omitempty"`
	Schema    *schema `json:"schema,omitempty"`
	Truncated bool    `json:"truncated"`
	// TotalRowCount is kept of an external result, which the driver holds to
	// it.
	TotalRowCount int64 `json:"total_row_count,omitempty"`
}

type schema struct {
	ColumnCount int      `json:"column_count,omitempty"`
	Columns     []column `json:"columns,omitempty"`
}

type column struct {
	Name     string `json:"name,omitempty"`
	TypeText string `json:"type_text,omitempty"`
	TypeName string `json:"type_name,omitempty"`
	Position int    `json:"position,omitempty"`
	Nullable bool   `json:"nullable"`
	Comment  string `json:"comment,omitempty"`
	TypeJSON string `json:"type_json,omitempty"`
	// PartitionIndex is 0 for the first partition and absent for no partition.
	PartitionIndex *int      `json:"partition_index,omitempty"`
	Mask           *function `json:"mask,omitempty"`
}

// function is a column mask or a row filter.
type function struct {
	Name             string   `json:"function_name"`
	UsingColumnNames []string `json:"using_column_names,omitempty"`
	InputColumnNames []string `json:"input_column_names,omitempty"`
}

type result struct {
	ChunkIndex     int         `json:"chunk_index,omitempty"`
	RowOffset      int         `json:"row_offset,omitempty"`
	DataArray      [][]*string `json:"data_array,omitempty"`
	NextChunkIndex int         `json:"next_chunk_index,omitempty"`

	ExternalLinks []externalLink `json:"external_links,omitempty"`
}

type externalLink struct {
	ChunkIndex     int               `json:"chunk_index,omitempty"`
	RowOffset      int               `json:"row_offset,omitempty"`
	RowCount       int               `json:"row_count,omitempty"`
	NextChunkIndex int               `json:"next_chunk_index,omitempty"`
	ExternalLink   string            `json:"external_link,omitempty"`
	HTTPHeaders    map[string]string `json:"http_headers,omitempty"`
}

// hideLinks replaces each presigned URL with its stand-in and drops its
// headers.
func (r *result) hideLinks(links *links) {
	for i, link := range r.ExternalLinks {
		r.ExternalLinks[i].ExternalLink = links.standIn(link)
		r.ExternalLinks[i].HTTPHeaders = nil
	}
}

func narrowStatement(links *links, body []byte) ([]byte, bool) {
	var response statementAnswer
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	// A plan names the expression IDs Spark assigned, which move between runs.
	if response.Manifest != nil && response.Manifest.Schema != nil && len(response.Manifest.Schema.Columns) == 1 && response.Manifest.Schema.Columns[0].Name == "plan" && response.Result != nil {
		for i, row := range response.Result.DataArray {
			for j, cell := range row {
				if cell != nil {
					plan := narrowPlan(*cell)
					response.Result.DataArray[i][j] = &plan
				}
			}
		}
	}
	if response.Manifest != nil && response.Manifest.Schema != nil && response.Result != nil {
		for i, column := range response.Manifest.Schema.Columns {
			if column.Name != "information" {
				continue
			}
			for _, row := range response.Result.DataArray {
				if i < len(row) && row[i] != nil {
					kept := narrowInformation(*row[i])
					row[i] = &kept
				}
			}
		}
	}
	if response.Result != nil && len(response.Result.ExternalLinks) > 0 {
		response.Result.hideLinks(links)
	} else if response.Manifest != nil {
		response.Manifest.TotalRowCount = 0
	}
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

// planStep is a line of a plan that states one of its steps, after the marks of
// its branch, and relationStep one that reads a table, up to its columns.
var (
	planStep     = regexp.MustCompile(`^(?:[ :]*[:+]- )?~?[A-Z]\w*(?: |$)`)
	relationStep = regexp.MustCompile(`^[ :+-]*~?Relation [^\[]*\[[^\]]*\]`)
	// planNumber is a number that Spark gives an expression or a query of a WITH
	// clause, and userName what it writes for current_user().
	planNumber = regexp.MustCompile(`#[0-9]+|\b(?:CTERelationDef|CTERelationRef|UnionLoop|UnionLoopRef) [0-9]+`)
	userName   = regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`)
)

// narrowPlan keeps, of a plan with its logical steps (EXPLAIN EXTENDED), those of
// the analyzed one, with its numbers counted from 1: the rest states the tables'
// locations and their owner. A plan without them, a physical one or an error,
// loses its numbers alone. Of a plan with its costs (EXPLAIN COST) the physical
// one goes, which states the locations.
func narrowPlan(plan string) string {
	if strings.HasPrefix(plan, "== Optimized Logical Plan ==\n") {
		plan, _, _ = strings.Cut(plan, "\n\n== Physical Plan ==")
	}
	_, analyzed, ok := strings.Cut(plan, "== Analyzed Logical Plan ==\n")
	if !ok {
		return expressionID.ReplaceAllString(plan, "#0")
	}
	analyzed, _, _ = strings.Cut(analyzed, "\n== Optimized Logical Plan ==")
	_, analyzed, _ = strings.Cut(analyzed, "\n") // after its columns and their types
	var steps []string
	for line := range strings.Lines(analyzed) {
		line = strings.TrimRight(line, "\n")
		// What a table's own description adds has no branch.
		if !planStep.MatchString(line) || len(steps) > 0 && !strings.Contains(line, "- ") {
			continue
		}
		if relation := relationStep.FindString(line); relation != "" {
			line = relation
		}
		steps = append(steps, line)
	}
	numbers := map[string]int{}
	narrowed := planNumber.ReplaceAllStringFunc(strings.Join(steps, "\n"), func(name string) string {
		at := strings.LastIndexAny(name, "# ") + 1
		kind := "#"
		if name[0] != '#' {
			kind = "query"
		}
		n, ok := numbers[kind+name[at:]]
		if !ok {
			n = len(numbers) + 1
			numbers[kind+name[at:]] = n
		}
		return name[:at] + strconv.Itoa(n)
	})
	return "== Analyzed Logical Plan ==\n" + userName.ReplaceAllString(narrowed, "user@example.com")
}

func narrowResultChunk(links *links, body []byte) ([]byte, bool) {
	var response result
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	response.hideLinks(links)
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

func narrowCatalogs(body []byte) ([]byte, bool) {
	var response struct {
		Catalogs []struct {
			Name string `json:"name"`
		} `json:"catalogs"`
		NextPageToken string `json:"next_page_token,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	sort.Slice(response.Catalogs, func(i, j int) bool { return response.Catalogs[i].Name < response.Catalogs[j].Name })
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

func narrowSchemas(body []byte) ([]byte, bool) {
	var response struct {
		Schemas []struct {
			Name string `json:"name"`
		} `json:"schemas"`
		NextPageToken string `json:"next_page_token,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	sort.Slice(response.Schemas, func(i, j int) bool { return response.Schemas[i].Name < response.Schemas[j].Name })
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

func sortColumns(columns []column) {
	sort.SliceStable(columns, func(i, j int) bool {
		if columns[i].Position != columns[j].Position {
			return columns[i].Position < columns[j].Position
		}
		return columns[i].Name < columns[j].Name
	})
}

func narrowTables(body []byte) ([]byte, bool) {
	var response struct {
		Tables        []table `json:"tables"`
		NextPageToken string  `json:"next_page_token,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	for i := range response.Tables {
		sortColumns(response.Tables[i].Columns)
		response.Tables[i].keepProperties()
	}
	sort.Slice(response.Tables, func(i, j int) bool { return response.Tables[i].Name < response.Tables[j].Name })
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

type table struct {
	Name             string            `json:"name"`
	CatalogName      string            `json:"catalog_name,omitempty"`
	SchemaName       string            `json:"schema_name,omitempty"`
	TableType        string            `json:"table_type,omitempty"`
	DataSourceFormat string            `json:"data_source_format,omitempty"`
	ViewDefinition   string            `json:"view_definition,omitempty"`
	Comment          string            `json:"comment,omitempty"`
	Columns          []column          `json:"columns,omitempty"`
	RowFilter        *function         `json:"row_filter,omitempty"`
	Properties       map[string]string `json:"properties,omitempty"`
}

// madeUpProperties are the prefixes of the properties the service writes for
// itself: when a table last changed, the names it made up for hidden columns, IDs,
// and every setting of the session that wrote a view.
var madeUpProperties = []string{
	"delta.lastCommitTimestamp", "delta.lastUpdateVersion", "delta.rowTracking.materialized",
	"io.unitycatalog.", "pipelines.", "spark.internal.", "spark.sql.statistics.",
	"view.sqlConfig.", "write.data.path", "write.metadata.path",
}

// readProperties are the ones of those the driver reads: no statement of a table
// states them.
var readProperties = []string{
	"spark.internal.materialized_view.refresh_policy", "spark.sql.statistics.numRows", "spark.sql.statistics.totalSize",
}

// keepProperties drops the properties the service makes up, which the driver
// leaves out of a definition.
func (t *table) keepProperties() {
	maps.DeleteFunc(t.Properties, func(name, _ string) bool {
		return !slices.Contains(readProperties, name) && slices.ContainsFunc(madeUpProperties, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
	})
}

// routine is a function or procedure, without its owner, its IDs and the settings
// of the session that wrote it.
type routine struct {
	Name              string             `json:"name"`
	CatalogName       string             `json:"catalog_name,omitempty"`
	SchemaName        string             `json:"schema_name,omitempty"`
	DataType          string             `json:"data_type,omitempty"`
	FullDataType      string             `json:"full_data_type,omitempty"`
	RoutineBody       string             `json:"routine_body,omitempty"`
	RoutineDefinition string             `json:"routine_definition,omitempty"`
	ExternalLanguage  string             `json:"external_language,omitempty"`
	ParameterStyle    string             `json:"parameter_style,omitempty"`
	IsDeterministic   bool               `json:"is_deterministic,omitempty"`
	SQLDataAccess     string             `json:"sql_data_access,omitempty"`
	SecurityType      string             `json:"security_type,omitempty"`
	Comment           string             `json:"comment,omitempty"`
	Properties        string             `json:"properties,omitempty"`
	InputParams       *routineParameters `json:"input_params,omitempty"`
	ReturnParams      *routineParameters `json:"return_params,omitempty"`
}

type routineParameters struct {
	Parameters []struct {
		Name             string `json:"name"`
		TypeText         string `json:"type_text,omitempty"`
		TypeJSON         string `json:"type_json,omitempty"`
		Position         int    `json:"position"`
		ParameterDefault string `json:"parameter_default,omitempty"`
		Comment          string `json:"comment,omitempty"`
	} `json:"parameters,omitempty"`
}

func (r *routine) keepProperties() error {
	if r.Properties == "" {
		return nil
	}
	properties := map[string]string{}
	if err := json.Unmarshal([]byte(r.Properties), &properties); err != nil {
		return err
	}
	maps.DeleteFunc(properties, func(name, _ string) bool { return strings.HasPrefix(name, "sqlConfig.") })
	kept, err := json.Marshal(properties)
	r.Properties = string(kept)
	return err
}

func narrowRoutines(body []byte) ([]byte, bool) {
	var response struct {
		Functions     []routine `json:"functions"`
		NextPageToken string    `json:"next_page_token,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	for i := range response.Functions {
		if err := response.Functions[i].keepProperties(); err != nil {
			return nil, false
		}
	}
	sort.Slice(response.Functions, func(i, j int) bool { return response.Functions[i].Name < response.Functions[j].Name })
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

func narrowRoutine(body []byte) ([]byte, bool) {
	var response routine
	if json.Unmarshal(body, &response) != nil || response.Name == "" || response.keepProperties() != nil {
		return nil, false
	}
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

// narrowSession keeps the session's ID, which the tape replaces.
func narrowSession(body []byte) ([]byte, bool) {
	var response struct {
		SessionID string `json:"session_id,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}

// narrowInformation keeps the constraints of what SHOW TABLE EXTENDED states of
// a table, which also names its owner, its storage and when it was created.
func narrowInformation(information string) string {
	start := strings.LastIndex(information, "\nTable Constraints: ")
	if start < 0 {
		return ""
	}
	line, _, _ := strings.Cut(information[start+1:], "\n")
	return "\n" + line + "\n"
}

func narrowWorkspaceList(body []byte) ([]byte, bool) {
	var response struct {
		Objects []struct {
			Path       string `json:"path"`
			ObjectType string `json:"object_type,omitempty"`
		} `json:"objects"`
		NextPageToken string `json:"next_page_token,omitempty"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, false
	}
	sort.Slice(response.Objects, func(i, j int) bool { return response.Objects[i].Path < response.Objects[j].Path })
	narrowed, err := json.Marshal(response)
	return narrowed, err == nil
}
