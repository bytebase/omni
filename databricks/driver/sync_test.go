package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	sdkconfig "github.com/databricks/databricks-sdk-go/config"
	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
	dbsql "github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// fakeCatalog is a workspace of one catalog, cat, whose answers keep no order.
type fakeCatalog struct {
	t *testing.T
	// tables are the listings by schema.
	tables map[string][]catalogapi.TableInfo
	// constraints are what SHOW TABLE EXTENDED states of a table, by its name.
	constraints map[string]string
	// refused is an object whose statement the workspace refuses.
	refused string

	mu sync.Mutex
	// requests counts the requests, and statements are those it was sent.
	requests   int
	statements []string
}

func (w *fakeCatalog) RoundTrip(r *http.Request) (*http.Response, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.requests++
	const root = "/api/2.1/unity-catalog/"
	switch r.URL.Path {
	case root + "catalogs":
		return jsonResponse(r, http.StatusOK, catalogapi.ListCatalogsResponse{Catalogs: []catalogapi.CatalogInfo{{Name: "system"}, {Name: "cat"}}})
	case root + "schemas":
		var answer catalogapi.ListSchemasResponse
		for name := range w.tables {
			answer.Schemas = append(answer.Schemas, catalogapi.SchemaInfo{Name: name})
		}
		return jsonResponse(r, http.StatusOK, answer)
	case root + "tables":
		return jsonResponse(r, http.StatusOK, catalogapi.ListTablesResponse{Tables: w.tables[r.URL.Query().Get("schema_name")]})
	default:
	}
	var request statementRequest
	require.NoError(w.t, json.NewDecoder(r.Body).Decode(&request))
	w.statements = append(w.statements, request.Statement)
	text := func(names ...string) []dbsql.ColumnInfo {
		columns := make([]dbsql.ColumnInfo, len(names))
		for i, name := range names {
			columns[i] = dbsql.ColumnInfo{Name: name, TypeName: dbsql.ColumnInfoTypeNameString}
		}
		return columns
	}
	if strings.Contains(request.Statement, "table_constraints") {
		var rows [][]*string
		for name := range w.constraints {
			rows = append(rows, cells("sch", name, name+"_pk"))
		}
		return jsonResponse(r, http.StatusOK, newFakeWorkspace(text("table_schema", "table_name", "constraint_name"), rows).response)
	}
	if _, pattern, ok := strings.Cut(request.Statement, "SHOW TABLE EXTENDED IN `cat`.`sch` LIKE "); ok {
		rows := [][]*string{cells("sch", "matched_too", "false", "Name: matched_too\n")}
		for _, name := range strings.Split(strings.Trim(pattern, "'"), "|") {
			rows = append(rows, cells("sch", name, "false", "Owner: o\nTable Constraints: ["+w.constraints[name]+"]\nSchema: root"))
		}
		return jsonResponse(r, http.StatusOK, newFakeWorkspace(text("database", "tableName", "isTemporary", "information"), rows).response)
	}
	name, ok := strings.CutPrefix(request.Statement, "SHOW CREATE TABLE ")
	require.True(w.t, ok, request.Statement)
	if name == w.refused {
		return jsonResponse(r, http.StatusOK, statementResponse{Status: &dbsql.StatementStatus{
			State: dbsql.StatementStateFailed, Error: &dbsql.ServiceError{ErrorCode: "PERMISSION_DENIED", Message: "no"},
		}})
	}
	stmt := "CREATE TABLE " + name + "\n"
	if strings.HasSuffix(name, ".`mv`") {
		stmt = "CREATE MATERIALIZED VIEW " + name + "\nSCHEDULE EVERY 1 WEEKS\nAS SELECT * FROM Z_View JOIN twice\n"
	}
	return jsonResponse(r, http.StatusOK, newFakeWorkspace(text("createtab_stmt"), [][]*string{cells(stmt)}).response)
}

func (w *fakeCatalog) sync(catalog string) (*metadatapb.DatabaseSchemaMetadata, error) {
	client, err := databricks.NewWorkspaceClient(&databricks.Config{
		Host: "https://workspace.invalid", Token: "t", HTTPTransport: w,
		HostMetadataResolver: func(context.Context, string) (*sdkconfig.HostMetadata, error) { return nil, nil },
	})
	require.NoError(w.t, err)
	return (&Driver{client: client, warehouseID: "w", catalog: catalog, parallel: 4}).SyncDatabase(context.Background())
}

func newFakeCatalog(t *testing.T) *fakeCatalog {
	table := func(schema, name string, kind catalogapi.TableType, query string) catalogapi.TableInfo {
		return catalogapi.TableInfo{
			CatalogName: "cat", SchemaName: schema, Name: name, TableType: kind, ViewDefinition: query, Comment: "about " + name,
			DataSourceFormat: catalogapi.DataSourceFormatDelta,
			Columns: []catalogapi.ColumnInfo{
				{Name: "b", TypeName: catalogapi.ColumnTypeNameLong, Position: 1, Nullable: true, Comment: "second", TypeJson: `{"name":"b","type":"long","nullable":true,"metadata":{"comment":"second"}}`},
				{Name: "a", TypeName: catalogapi.ColumnTypeNameDecimal, TypeJson: `{"name":"a","type":"decimal(12,2)","nullable":false,"metadata":{"CURRENT_DEFAULT":"1.5"}}`},
			},
			Properties: map[string]string{
				"view.catalogAndNamespace.part.0": "cat", "view.catalogAndNamespace.part.1": "other", "view.sqlConfig.a": "b",
			},
		}
	}
	metric := table("sch", "metric", catalogapi.TableTypeMetricView, "\nsource: m\njoins:\n  - name: j\n    source: sch.b\n")
	files := table("sch", "files", catalogapi.TableTypeExternal, "")
	files.DataSourceFormat = catalogapi.DataSourceFormatParquet
	external := table("sch", "external", catalogapi.TableTypeExternal, "")
	external.StorageLocation = "s3://bucket/it's"
	tables := []catalogapi.TableInfo{
		table("sch", "z_view", catalogapi.TableTypeView, "SELECT * FROM t JOIN sch.m"),
		table("sch", "foreign", catalogapi.TableTypeForeign, ""),
		table("sch", "stream", catalogapi.TableTypeStreamingTable, ""),
		table("sch", "mv", catalogapi.TableTypeMaterializedView, "SELECT * FROM Z_View JOIN twice"),
		table("sch", "m", catalogapi.TableTypeManaged, ""),
		table("sch", "clone", catalogapi.TableTypeManagedShallowClone, ""),
		table("sch", "twice", catalogapi.TableTypeManaged, ""),
		metric, files, external,
		table("sch", "b", catalogapi.TableTypeManaged, ""),
	}
	for i := range tables {
		if tables[i].ViewDefinition == "" {
			tables[i].Properties = nil
		}
	}
	return &fakeCatalog{
		t: t,
		tables: map[string][]catalogapi.TableInfo{
			"sch":                tables,
			"other":              {table("other", "twice", catalogapi.TableTypeView, "SELECT 1")},
			"information_schema": {table("information_schema", "tables", catalogapi.TableTypeView, "SELECT 1")},
			"empty":              nil,
		},
		constraints: map[string]string{"m": "(m_pk,PRIMARY KEY (`a`) RELY)"},
	}
}

func TestSyncDatabaseKeepsTheSyncedKinds(t *testing.T) {
	w := newFakeCatalog(t)
	got, err := w.sync("cat")
	require.NoError(t, err)
	columns := []*metadatapb.ColumnMetadata{
		{Name: "a", Type: "DECIMAL(12,2)", Default: "1.5"},
		{Name: "b", Type: "BIGINT", Position: 1, Nullable: true, Comment: "second"},
	}
	const body = "\n  `a` DECIMAL(12,2) NOT NULL DEFAULT 1.5,\n  `b` BIGINT COMMENT 'second'"
	table := func(name, constraint string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{
			Name: name, Comment: "about " + name, Columns: columns,
			CreateOptions: "CREATE TABLE `cat`.`sch`.`" + name + "` (" + body + constraint + ")\nUSING DELTA\nCOMMENT 'about " + name + "'",
		}
	}
	view := func(schema, name, query string) *metadatapb.ViewMetadata {
		return &metadatapb.ViewMetadata{
			Name: name, Comment: "about " + name, Columns: columns,
			Definition: "CREATE VIEW `cat`.`" + schema + "`.`" + name + "` (\n  `a`,\n  `b` COMMENT 'second')\nCOMMENT 'about " + name + "'\n" + query,
		}
	}
	zView := view("sch", "z_view", "AS SELECT * FROM `cat`.`other`.`t` JOIN `cat`.`sch`.`m`")
	zView.DependencyColumns = []*metadatapb.DependencyColumn{{Schema: "other", Table: "t"}, {Schema: "sch", Table: "m"}}
	metric := view("sch", "metric", "WITH METRICS\nLANGUAGE YAML\nAS $$\nsource: m\njoins:\n  - name: j\n    source: sch.b\n$$")
	metric.DependencyColumns = []*metadatapb.DependencyColumn{{Schema: "other", Table: "m"}, {Schema: "sch", Table: "b"}}
	want := &metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "empty"},
		{Name: "information_schema", Views: []*metadatapb.ViewMetadata{{Name: "tables", Definition: "SELECT 1", Comment: "about tables", Columns: columns}}},
		{Name: "other", Views: []*metadatapb.ViewMetadata{view("other", "twice", "AS SELECT 1")}},
		{
			Name:   "sch",
			Tables: []*metadatapb.TableMetadata{table("b", ""), table("clone", ""), table("m", ",\n  CONSTRAINT `m_pk` PRIMARY KEY (`a`) RELY"), table("twice", "")},
			ExternalTables: []*metadatapb.ExternalTableMetadata{
				{Name: "external", Comment: "about external", Columns: columns, CreateOptions: "CREATE TABLE `cat`.`sch`.`external` (" + body + ")\nUSING DELTA\nCOMMENT 'about external'\nLOCATION 's3://bucket/it\\'s'"},
				{Name: "files", Comment: "about files", Columns: columns, CreateOptions: "CREATE TABLE `cat`.`sch`.`files`"},
			},
			Views: []*metadatapb.ViewMetadata{metric, zView},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{
				{
					Name: "mv", Comment: "about mv", Columns: columns,
					// Two schemas have a twice, so which one it reads is not known.
					Definition:        "CREATE MATERIALIZED VIEW `cat`.`sch`.`mv`\nSCHEDULE EVERY 1 WEEKS\nAS SELECT * FROM `cat`.`sch`.`Z_View` JOIN twice",
					DependencyColumns: []*metadatapb.DependencyColumn{{Schema: "sch", Table: "z_view"}},
				},
				{Name: "stream", Comment: "about stream", Columns: columns, Definition: "CREATE TABLE `cat`.`sch`.`stream`"},
			},
		},
	}}
	require.Empty(t, cmp.Diff(want, got, protocmp.Transform()))
}

// TestSyncDatabaseAsksNothingForEachTable holds that a sync's requests grow with
// the schemas and the tables that have keys, not with the tables.
func TestSyncDatabaseAsksNothingForEachTable(t *testing.T) {
	w := newFakeCatalog(t)
	managed, view := w.tables["sch"][4], w.tables["sch"][0]
	require.Equal(t, "m", managed.Name)
	w.tables = map[string][]catalogapi.TableInfo{"sch": nil}
	w.constraints = map[string]string{}
	const count = 3 * constraintsPerStatement
	for i := range count {
		managed.Name, view.Name = fmt.Sprintf("t%d", i), fmt.Sprintf("v%d", i)
		w.tables["sch"] = append(w.tables["sch"], managed, view)
		w.constraints[managed.Name] = "(" + managed.Name + "_pk,PRIMARY KEY (`a`))"
	}
	got, err := w.sync("cat")
	require.NoError(t, err)
	require.Len(t, got.Schemas[0].Tables, count)
	require.Len(t, got.Schemas[0].Views, count)
	for _, table := range got.Schemas[0].Tables {
		require.Contains(t, table.CreateOptions, "CONSTRAINT `"+table.Name+"_pk` PRIMARY KEY (`a`)")
	}
	// The catalogs, the schemas, the tables, the names of the constraints, and
	// the constraints of 200 tables at a time.
	require.Equal(t, 7, w.requests)
	require.Len(t, w.statements, 4)
}

func TestParseConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, information string
		names, want       []string
	}{
		{
			name:        "a name with a comma that starts with another's, and a column with a parenthesis",
			information: "Comment: \nTable Constraints: [(p,no)]\nTable Constraints: [(p,1,PRIMARY KEY (`a)`, `b`) RELY), (p,FOREIGN KEY (`a`) REFERENCES `c`.`s`.`t` (`x`))]\nSchema: root",
			names:       []string{"p", "p,1"},
			want:        []string{"CONSTRAINT `p,1` PRIMARY KEY (`a)`, `b`) RELY", "CONSTRAINT `p` FOREIGN KEY (`a`) REFERENCES `c`.`s`.`t` (`x`)"},
		},
		{name: "none stated", information: "Owner: o\n", names: []string{"p"}},
		{name: "one more than is known", information: "\nTable Constraints: [(p,PRIMARY KEY (`a`)), (q,FOREIGN KEY (`a`))]", names: []string{"p"}},
		{name: "one of another name", information: "\nTable Constraints: [(q,PRIMARY KEY (`a`))]", names: []string{"p"}},
		{name: "cut short", information: "\nTable Constraints: [(p,PRIMARY KEY (`a`", names: []string{"p"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, parseConstraints(tc.information, tc.names))
		})
	}
}

// TestMetricViewReads reads sources in the forms of YAML the pinned workspace
// accepted.
func TestMetricViewReads(t *testing.T) {
	for _, tc := range []struct {
		name, yaml string
		properties map[string]string
		want       []string
	}{
		{name: "a comment", yaml: "source: s.t # upstream\n", want: []string{"cat.s.t"}},
		{name: "a comment on the next line", yaml: "source: s.t\n  # upstream\ndimensions:\n", want: []string{"cat.s.t"}},
		{name: "quoted keys and values", yaml: "\"source\" : 's.t'  # up\njoins:\n  - 'source': \"s.u\" # j\n    name: u\n", want: []string{"cat.s.t", "cat.s.u"}},
		{name: "a flow mapping", yaml: "joins:\n  - {name: u, source: s.u, on: source.id = u.id}\n", want: []string{"cat.s.u"}},
		{name: "a query", yaml: "joins:\n  - name: u\n    source: SELECT a FROM s.u\n    on: x\n", want: []string{"cat.s.u"}},
		{name: "a query over lines", yaml: "joins:\n  - name: u\n    source: |\n      SELECT a -- # b\n      FROM s.u\n    on: x\n", want: []string{"cat.s.u"}},
		{name: "a query in quotes", yaml: `source: "SELECT \"a\" FROM s.t"`, want: []string{"cat.s.t"}},
		{name: "CRLF", yaml: "source: t\r\ndimensions:\r\n", want: []string{"cat.own.t"}},
		{name: "the listing's name", yaml: "? source\n: s.t\n", properties: map[string]string{"metric_view.from.name": "s.t"}, want: []string{"cat.s.t"}},
		{name: "the listing's query", properties: map[string]string{"metric_view.from.sql": "SELECT 1 FROM t"}, want: []string{"cat.own.t"}},
		{name: "none", yaml: "dimensions:\n  - name: source\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			properties := map[string]string{"view.catalogAndNamespace.part.0": "cat", "view.catalogAndNamespace.part.1": "own"}
			maps.Copy(properties, tc.properties)
			require.Equal(t, tc.want, metricViewReads(&catalogapi.TableInfo{ViewDefinition: tc.yaml, Properties: properties}))
		})
	}
}

func TestIcebergProperty(t *testing.T) {
	require.False(t, isIcebergProperty("custom.marker", ""))
	require.True(t, isIcebergProperty("gc.enabled", "false"))
	require.False(t, isIcebergProperty("gc.enabled", "true"))
}

func TestSyncDatabaseErrors(t *testing.T) {
	_, err := newFakeCatalog(t).sync("gone")
	require.ErrorIs(t, err, driver.ErrNotFound)

	w := newFakeCatalog(t)
	w.refused = "`cat`.`sch`.`mv`"
	_, err = w.sync("cat")
	require.ErrorContains(t, err, "failed to read the statement of `cat`.`sch`.`mv`")
	require.ErrorContains(t, err, "PERMISSION_DENIED")
}

func TestVersionFromResult(t *testing.T) {
	for _, tc := range []struct {
		name    string
		result  *driver.Result
		want    string
		wantErr bool
	}{
		{
			name:   "the two-word answer",
			result: &driver.Result{Rows: [][]driver.Value{{{Kind: driver.String, String: "4.2.0 1.0.0"}}}},
			want:   "4.2.0",
		},
		{
			name:    "no rows",
			result:  &driver.Result{},
			wantErr: true,
		},
		{
			name:    "two rows",
			result:  &driver.Result{Rows: [][]driver.Value{{{Kind: driver.String, String: "1"}}, {{Kind: driver.String, String: "2"}}}},
			wantErr: true,
		},
		{
			name:    "not a string",
			result:  &driver.Result{Rows: [][]driver.Value{{{Kind: driver.Int64, Int64: 1}}}},
			wantErr: true,
		},
		{
			name:    "empty",
			result:  &driver.Result{Rows: [][]driver.Value{{{Kind: driver.String, String: "  "}}}},
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := versionFromResult(tc.result)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("versionFromResult accepted %+v", tc.result)
				}
				return
			}
			if err != nil {
				t.Fatalf("versionFromResult: %v", err)
			}
			if got != tc.want {
				t.Errorf("versionFromResult = %q, want %q", got, tc.want)
			}
		})
	}
}
