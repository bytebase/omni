package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/dynamodb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata")

// TestSyncDatabase syncs the fixture's region and holds the result to
// testdata/sync/database.json.
func TestSyncDatabase(t *testing.T) {
	database, err := newDriver(t).SyncDatabase(context.Background())
	require.NoError(t, err)
	writeOrCompareGolden(t, filepath.Join("testdata", "sync", "database.json"), database)
}

// TestSyncDatabaseReadsWhatTheEndpointReports holds the parts of a synced table
// that the golden alone would not make obvious: the key schema as indexes and
// columns, and the item count the endpoint estimates.
func TestSyncDatabaseReadsWhatTheEndpointReports(t *testing.T) {
	database, err := newDriver(t).SyncDatabase(context.Background())
	require.NoError(t, err)
	require.Equal(t, testDatabaseName, database.Name)
	require.Len(t, database.Schemas, 1)

	tables := map[string]*metadatapb.TableMetadata{}
	for _, table := range database.Schemas[0].Tables {
		tables[table.Name] = table
	}
	require.Len(t, tables, 4, "the fixture holds four tables")

	people := tables[testcontainer.People]
	require.NotNil(t, people)
	// A partition key and a sort key, in the order DescribeTable reports them.
	require.Equal(t, []string{"email", "id"}, columnNames(people))
	require.Equal(t, "id", people.Indexes[0].Name)
	require.Equal(t, "HASH", people.Indexes[0].Type)
	require.Equal(t, "email", people.Indexes[1].Name)
	require.Equal(t, "RANGE", people.Indexes[1].Type)
	require.Equal(t, int64(testcontainer.PeopleCount), people.RowCount)

	// A table whose key has no sort key still reports a RANGE index, empty: the
	// driver writes one for each key type whatever the table has. Bytebase's
	// driver did the same.
	orders := tables[testcontainer.Orders]
	require.NotNil(t, orders)
	require.Equal(t, []string{"pk"}, columnNames(orders))
	require.Len(t, orders.Indexes, 1, "a key with no sort key reports no RANGE index")
	require.Equal(t, "HASH", orders.Indexes[0].Type)

	// A secondary index is an index of the table, and an attribute it keys on is
	// a column whether or not the table's own key names it.
	paged := tables[testcontainer.Paged]
	require.NotNil(t, paged)
	require.Equal(t, []string{"label", "owner", "seq"}, columnNames(paged))
	require.Len(t, paged.Indexes, 4)
	indexes := map[string]*metadatapb.IndexMetadata{}
	for _, index := range paged.Indexes {
		indexes[index.Name] = index
	}
	require.Equal(t, "GLOBAL SECONDARY", indexes[testcontainer.GlobalIndex].Type)
	require.Equal(t, []string{"label"}, indexes[testcontainer.GlobalIndex].Expressions)
	require.Equal(t, "LOCAL SECONDARY", indexes[testcontainer.LocalIndex].Type)
	require.Equal(t, []string{"owner", "label"}, indexes[testcontainer.LocalIndex].Expressions)
}

// TestListAllTablesWalksPages holds that the listing the driver reads is every
// table of a region, not the first answer's 100 names.
func TestListAllTablesWalksPages(t *testing.T) {
	d := &Driver{client: OpenTapePaged(t)}
	tables, err := d.listAllTables(context.Background())
	require.NoError(t, err)
	require.Equal(t, testcontainer.PagedTableNames(), tables)
}

// TestSyncDatabaseSkipsTablesTheRoleCannotDescribe holds the sync of a listing
// the credential may read but may not describe in full: the denied table is left
// out and named in a warning, the tables either side of it are synced, and the
// listing is still read to its end. A live endpoint cannot answer this way for a
// test because IAM decides what a role may describe, and the pinned endpoint is
// not IAM.
func TestSyncDatabaseSkipsTablesTheRoleCannotDescribe(t *testing.T) {
	logs := captureLogs(t)
	client := &describeClient{
		tables: []string{"people", "secret", "orders"},
		denied: map[string]string{
			// The code DescribeTable refuses with, as client.go wraps it.
			"secret": "AccessDeniedException",
		},
	}
	d := &Driver{
		client:       client,
		databaseName: testDatabaseName,
	}

	database, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"people", "orders"}, tableNames(database))
	require.Equal(t, []string{"people", "secret", "orders"}, client.described,
		"the sync stopped at the denied table instead of skipping it")

	warning := captureLine(t, logs, "secret")
	require.Contains(t, warning, "skipped DynamoDB table the role cannot describe", "no warning named the skipped table")
	require.Contains(t, warning, "AccessDeniedException")
}

// TestSyncDatabaseFailsForEveryOtherDescribeFailure holds that only a refusal
// skips a table: the throttling and the connection failure a region really hits
// still fail the sync, with the error the client reported.
func TestSyncDatabaseFailsForEveryOtherDescribeFailure(t *testing.T) {
	t.Run("throttled", func(t *testing.T) {
		d := &Driver{
			client:       &describeClient{tables: []string{"people"}, denied: map[string]string{"people": "ThrottlingException"}},
			databaseName: testDatabaseName,
		}
		_, err := d.SyncDatabase(context.Background())
		require.ErrorContains(t, err, "ThrottlingException")
	})

	t.Run("unreachable", func(t *testing.T) {
		failure := errors.New("dial tcp 127.0.0.1:8000: connect: connection refused")
		d := &Driver{
			client:       &describeClient{tables: []string{"people"}, plainFailure: failure},
			databaseName: testDatabaseName,
		}
		_, err := d.SyncDatabase(context.Background())
		require.ErrorIs(t, err, failure)
	})
}

// TestSyncDatabaseSkipsAnAccessDeniedAnswer holds the skip against the AWS SDK's
// own error for a table the policy denies, which is what a deployed driver
// receives: the SDK's wrapper, then the HTTP response error, then the API error
// carrying the code, with client.go's own wrap over all of it. The endpoint is
// the SDK's, reached as Config.Host names it, so no server is started.
func TestSyncDatabaseSkipsAnAccessDeniedAnswer(t *testing.T) {
	setHermeticAWSEnv(t)
	// A refusal is not worth retrying, and one attempt keeps the endpoint's
	// answer to one per table.
	t.Setenv("AWS_MAX_ATTEMPTS", "1")

	for _, code := range []string{"AccessDeniedException", "AccessDenied", "UnauthorizedOperation"} {
		t.Run(code, func(t *testing.T) {
			logs := captureLogs(t)
			server := newDeniedTableServer(t, code)

			d, err := Open(context.Background(), endpointConfig(server.URL))
			require.NoError(t, err)
			defer func() { require.NoError(t, d.Close()) }()

			database, err := d.SyncDatabase(context.Background())
			require.NoError(t, err)
			require.Equal(t, []string{"a", "c"}, tableNames(database), "the denied table was synced or the others were lost")
			require.Contains(t, captureLine(t, logs, "table=b"), code)
		})
	}
}

// describeClient answers the listing and the descriptions SyncDatabase makes.
// denied names the code each table is refused with; plainFailure answers every
// table with an error that is no API answer at all. The other calls the client
// interface names are embedded, as the driver makes none of them in a sync.
type describeClient struct {
	client
	tables       []string
	denied       map[string]string
	plainFailure error
	described    []string
}

func (c *describeClient) ListTables(_ context.Context, exclusiveStartTableName string, _ int32) ([]string, string, error) {
	if exclusiveStartTableName != "" {
		return nil, "", nil
	}
	return c.tables, "", nil
}

func (c *describeClient) DescribeTable(_ context.Context, tableName string) (*Table, error) {
	c.described = append(c.described, tableName)
	if code, denied := c.denied[tableName]; denied {
		return nil, fmt.Errorf("failed to describe table: %s: %w", tableName, apiError{Code: code, Message: "not authorized to perform: dynamodb:DescribeTable on " + tableName})
	}
	if c.plainFailure != nil {
		return nil, c.plainFailure
	}
	return &Table{
		Name:      tableName,
		Status:    tableStatusActive,
		ItemCount: 2,
		KeySchema: []KeySchemaElement{{AttributeName: "pk", KeyType: keyTypeHash}},
	}, nil
}

// apiError is an AWS API failure as the SDK reports one: the code the service
// named the failure with, and its message. Only an endpoint that refuses hands
// back the SDK's own type, so a test that holds the driver's reading of a code
// builds the shape.
type apiError struct {
	Code    string
	Message string
}

func (e apiError) Error() string        { return "api error " + e.Code + ": " + e.Message }
func (e apiError) ErrorCode() string    { return e.Code }
func (e apiError) ErrorMessage() string { return e.Message }

// newDeniedTableServer answers a listing of three tables and describes two of
// them, refusing table b with code as AWS refuses a table no policy allows.
func newDeniedTableServer(t *testing.T, code string) *httptest.Server {
	t.Helper()
	const message = "User: arn:aws:iam::123456789012:user/reader is not authorized to perform: dynamodb:DescribeTable on resource: arn:aws:dynamodb:us-east-1:123456789012:table/b because no identity-based policy allows the dynamodb:DescribeTable action"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		// The SDK checks the CRC32 of every DynamoDB answer, and a header set
		// after WriteHeader is dropped, so the body is built first.
		write := func(status int, body []byte) {
			w.Header().Set("x-amz-crc32", strconv.FormatUint(uint64(crc32.ChecksumIEEE(body)), 10))
			w.WriteHeader(status)
			_, _ = w.Write(body)
		}
		switch r.Header.Get("X-Amz-Target") {
		case "DynamoDB_20120810.ListTables":
			write(http.StatusOK, []byte(`{"TableNames":["a","b","c"]}`))
		case "DynamoDB_20120810.DescribeTable":
			var input struct{ TableName string }
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Errorf("unreadable DescribeTable request: %v", err)
				return
			}
			if input.TableName == "b" {
				w.Header().Set("X-Amzn-Errortype", code)
				write(http.StatusForbidden, []byte(`{"__type":"`+code+`","message":"`+message+`"}`))
				return
			}
			write(http.StatusOK, []byte(`{"Table":{"TableName":"`+input.TableName+`","TableStatus":"ACTIVE","ItemCount":2,"KeySchema":[{"AttributeName":"pk","KeyType":"HASH"}]}}`))
		default:
			t.Errorf("unexpected call %q", r.Header.Get("X-Amz-Target"))
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// tableNames returns the names of the tables a synced database reports, in the
// order the sync wrote them.
func tableNames(database *metadatapb.DatabaseSchemaMetadata) []string {
	var names []string
	for _, schema := range database.Schemas {
		for _, table := range schema.Tables {
			names = append(names, table.Name)
		}
	}
	return names
}

// captureLogs replaces slog's default handler for the test, so a test can hold
// what the driver logged, and puts the previous one back when it ends.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

// captureLine returns the logged line holding want, failing the test when none
// does, and clears what was captured so the next call sees only what came after.
func captureLine(t *testing.T, logs *bytes.Buffer, want string) string {
	t.Helper()
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.Contains(line, want) {
			logs.Reset()
			return line
		}
	}
	t.Fatalf("no logged line holds %q; logged:\n%s", want, logs.String())
	return ""
}

func columnNames(table *metadatapb.TableMetadata) []string {
	names := make([]string, 0, len(table.Columns))
	for _, column := range table.Columns {
		names = append(names, column.Name)
	}
	return names
}

// writeOrCompareGolden rewrites the golden under -update and otherwise compares
// the proto it holds to got. The bytes are not compared: protojson inserts an
// extra space after a key at random per build, so a golden recorded by one
// build does not match another's bytes.
func writeOrCompareGolden(t *testing.T, path string, got *metadatapb.DatabaseSchemaMetadata) {
	t.Helper()
	if *update {
		b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(got)
		require.NoError(t, err)
		writeOrCompareBytes(t, path, append(b, '\n'))
		return
	}
	want := readGolden(t, path)
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("%s (-want +got):\n%s", path, diff)
	}
}

func writeOrCompareBytes(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, got, 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	if diff := cmp.Diff(string(want), string(got)); diff != "" {
		t.Errorf("%s differs (-want +got):\n%s", path, diff)
	}
}

func readGolden(t *testing.T, path string) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	metadata := &metadatapb.DatabaseSchemaMetadata{}
	require.NoError(t, protojson.Unmarshal(b, metadata))
	return metadata
}
