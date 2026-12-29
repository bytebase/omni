package driver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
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
	// tables are the listings by schema, and reads what each view's own answer
	// states it reads, by its full name. Each was written in the schema other.
	tables map[string][]catalogapi.TableInfo
	reads  map[string][]string
	// refused is an object whose statement the workspace refuses.
	refused string
}

func (w *fakeCatalog) RoundTrip(r *http.Request) (*http.Response, error) {
	const root = "/api/2.1/unity-catalog/"
	switch path := r.URL.Path; {
	case path == root+"catalogs":
		return jsonResponse(r, http.StatusOK, catalogapi.ListCatalogsResponse{Catalogs: []catalogapi.CatalogInfo{{Name: "system"}, {Name: "cat"}}})
	case path == root+"schemas":
		var answer catalogapi.ListSchemasResponse
		for name := range w.tables {
			answer.Schemas = append(answer.Schemas, catalogapi.SchemaInfo{Name: name})
		}
		return jsonResponse(r, http.StatusOK, answer)
	case path == root+"tables":
		return jsonResponse(r, http.StatusOK, catalogapi.ListTablesResponse{Tables: w.tables[r.URL.Query().Get("schema_name")]})
	case strings.HasPrefix(path, root+"tables/"):
		reads, ok := w.reads[strings.TrimPrefix(path, root+"tables/")]
		require.True(w.t, ok, "read the dependencies of %s", path)
		dependencies := &catalogapi.DependencyList{}
		for _, name := range reads {
			dependencies.Dependencies = append(dependencies.Dependencies, catalogapi.Dependency{Table: &catalogapi.TableDependency{TableFullName: name}})
		}
		return jsonResponse(r, http.StatusOK, catalogapi.TableInfo{ViewDependencies: dependencies, Properties: map[string]string{
			"view.catalogAndNamespace.part.0": "cat", "view.catalogAndNamespace.part.1": "other",
		}})
	default:
		var request dbsql.ExecuteStatementRequest
		require.NoError(w.t, json.NewDecoder(r.Body).Decode(&request))
		name, ok := strings.CutPrefix(request.Statement, "SHOW CREATE TABLE ")
		require.True(w.t, ok, request.Statement)
		if name == w.refused {
			return jsonResponse(r, http.StatusOK, dbsql.StatementResponse{Status: &dbsql.StatementStatus{
				State: dbsql.StatementStateFailed, Error: &dbsql.ServiceError{ErrorCode: "PERMISSION_DENIED", Message: "no"},
			}})
		}
		stmt := "CREATE TABLE " + name + "\n"
		if strings.Contains(name, "view") {
			stmt = "CREATE VIEW sch.short AS SELECT * FROM t JOIN sch.m\n"
		}
		return jsonResponse(r, http.StatusOK, newFakeWorkspace([]dbsql.ColumnInfo{{Name: "createtab_stmt", TypeName: dbsql.ColumnInfoTypeNameString}}, [][]string{{stmt}}).response)
	}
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
		return catalogapi.TableInfo{CatalogName: "cat", SchemaName: schema, Name: name, TableType: kind, ViewDefinition: query, Comment: "about " + name, Columns: []catalogapi.ColumnInfo{
			{Name: "b", TypeName: catalogapi.ColumnTypeNameLong, Position: 1, Nullable: true, Comment: "second"},
			{Name: "a", TypeName: catalogapi.ColumnTypeNameString},
		}}
	}
	return &fakeCatalog{
		t: t,
		tables: map[string][]catalogapi.TableInfo{
			"sch": {
				table("sch", "z_view", catalogapi.TableTypeView, "SELECT * FROM t JOIN sch.m"),
				table("sch", "stream", catalogapi.TableTypeStreamingTable, ""),
				table("sch", "mv", catalogapi.TableTypeMaterializedView, "SELECT * FROM Z_View"),
				table("sch", "m", catalogapi.TableTypeManaged, ""),
				table("sch", "external", catalogapi.TableTypeExternal, ""),
				table("sch", "b", catalogapi.TableTypeManaged, ""),
			},
			"information_schema": {table("information_schema", "tables", catalogapi.TableTypeView, "SELECT 1")},
			"empty":              nil,
		},
		reads: map[string][]string{"cat.sch.z_view": {"cat.sch.m", "cat.other.t", "elsewhere.sch.m"}},
	}
}

func TestSyncDatabaseKeepsTheSyncedKinds(t *testing.T) {
	got, err := newFakeCatalog(t).sync("cat")
	require.NoError(t, err)
	columns := []*metadatapb.ColumnMetadata{
		{Name: "a", Type: "STRING"},
		{Name: "b", Type: "LONG", Position: 1, Nullable: true, Comment: "second"},
	}
	want := &metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "empty"},
		{Name: "information_schema", Views: []*metadatapb.ViewMetadata{{Name: "tables", Definition: "SELECT 1", Comment: "about tables", Columns: columns}}},
		{
			Name: "sch",
			Tables: []*metadatapb.TableMetadata{
				{Name: "b", Comment: "about b", Columns: columns, CreateOptions: "CREATE TABLE `cat`.`sch`.`b`"},
				{Name: "m", Comment: "about m", Columns: columns, CreateOptions: "CREATE TABLE `cat`.`sch`.`m`"},
			},
			ExternalTables: []*metadatapb.ExternalTableMetadata{{Name: "external", CreateOptions: "CREATE TABLE `cat`.`sch`.`external`"}},
			Views: []*metadatapb.ViewMetadata{{
				Name: "z_view", Comment: "about z_view", Columns: columns,
				Definition:        "CREATE VIEW `cat`.`sch`.`z_view` AS SELECT * FROM `cat`.`other`.`t` JOIN `cat`.`sch`.`m`",
				DependencyColumns: []*metadatapb.DependencyColumn{{Schema: "other", Table: "t"}, {Schema: "sch", Table: "m"}},
			}},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{
				Name: "mv", Comment: "about mv", Definition: "CREATE TABLE `cat`.`sch`.`mv`",
				DependencyColumns: []*metadatapb.DependencyColumn{{Schema: "sch", Table: "z_view"}},
			}},
		},
	}}
	require.Empty(t, cmp.Diff(want, got, protocmp.Transform()))
}

func TestSyncDatabaseErrors(t *testing.T) {
	_, err := newFakeCatalog(t).sync("gone")
	require.ErrorIs(t, err, driver.ErrNotFound)

	w := newFakeCatalog(t)
	w.refused = "`cat`.`sch`.`m`"
	_, err = w.sync("cat")
	require.ErrorContains(t, err, "failed to read the statement of `cat`.`sch`.`m`")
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
