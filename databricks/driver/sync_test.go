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

	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// fakeCatalog is a workspace of one catalog, cat, whose answers keep no order.
type fakeCatalog struct {
	t *testing.T
	// tables are the listings by schema.
	tables map[string][]catalogapi.TableInfo
	// routines are the functions and procedures by schema, and parameters the
	// rows information_schema has of theirs.
	routines   map[string][]catalogapi.FunctionInfo
	parameters [][]*string
	// constraints are what SHOW TABLE EXTENDED states of a table, by its name.
	constraints map[string]string
	// refused is an object whose statement the workspace refuses.
	refused string

	mu sync.Mutex
	// stated is what SHOW CREATE TABLE answers, by full name.
	stated map[string]string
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
	case root + "functions":
		return jsonResponse(r, http.StatusOK, catalogapi.ListFunctionsResponse{Functions: w.routines[r.URL.Query().Get("schema_name")]})
	case root + "functions/cat.sch.structs":
		return jsonResponse(r, http.StatusOK, catalogapi.FunctionInfo{InputParams: &catalogapi.FunctionParameterInfos{Parameters: []catalogapi.FunctionParameterInfo{
			{Name: "b", Position: 1, TypeJson: `{"name":"b","type":"long","nullable":true,"metadata":{"mode":"OUT"}}`},
			{Name: "a", ParameterDefault: "NULL", Comment: "it's", TypeJson: `{"name":"a","type":{"type":"struct","fields":[{"name":"x y","type":"integer","nullable":false,"metadata":{}}]},"nullable":true,"metadata":{}}`},
		}}})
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
	if request.Statement == "SHOW SYSTEM FUNCTIONS" {
		return jsonResponse(r, http.StatusOK, newFakeWorkspace(text("function"), [][]*string{cells("abs"), cells("max")}).response)
	}
	if strings.Contains(request.Statement, "routine_columns") {
		return jsonResponse(r, http.StatusOK, newFakeWorkspace(text("schema", "name", "mode", "position", "parameter", "type", "default", "comment"), w.parameters).response)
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
	stmt := w.stated[name]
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
		if tables[i].Name == "b" {
			tables[i].Properties = map[string]string{"spark.sql.statistics.numRows": "7000", "spark.sql.statistics.totalSize": "2358"}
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
		stated: map[string]string{
			"`cat`.`sch`.`mv`":     "CREATE MATERIALIZED VIEW `cat`.`sch`.`mv` (\n  a DECIMAL(12,2) NOT NULL DEFAULT 1.5,\n  b BIGINT COMMENT 'second')\nCOMMENT 'about mv'\nTBLPROPERTIES (\n  'clusterByAuto' = 'true',\n  'u' = 'v')\nSCHEDULE EVERY 1 WEEKS\nCLUSTER BY AUTO\nAS SELECT * FROM Z_View JOIN twice\n",
			"`cat`.`sch`.`stream`": "CREATE STREAMING TABLE `cat`.`sch`.`stream` (\n  a DECIMAL(12,2) NOT NULL DEFAULT 1.5,\n  b BIGINT COMMENT 'second',\n  CONSTRAINT p EXPECT (b > 0) ON VIOLATION DROP ROW)\nCOMMENT 'about stream'\nPARTITIONED BY (b)\nAS SELECT * FROM STREAM m\n",
			"`cat`.`sch`.`files`":  "CREATE TABLE cat.sch.files (\n  a DECIMAL(12,2) NOT NULL DEFAULT 1.5,\n  b BIGINT COMMENT 'second')\nUSING parquet\nOPTIONS (\n  'mergeSchema' = 'true')\nCOMMENT 'about files'\nLOCATION 's3://bucket/files'\n",
		},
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
	typed := []*metadatapb.ColumnMetadata{
		{Name: "a", Type: "DECIMAL(12,2)", Default: "1.5", Databricks: &metadatapb.DatabricksColumnMetadata{Type: "DECIMAL(12,2)"}},
		{Name: "b", Type: "BIGINT", Position: 1, Nullable: true, Comment: "second", Databricks: &metadatapb.DatabricksColumnMetadata{Type: "BIGINT"}},
	}
	table := func(name string, keys ...*metadatapb.IndexMetadata) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{
			Name: name, Comment: "about " + name, Columns: typed, Indexes: keys,
			Databricks: &metadatapb.DatabricksTableMetadata{Format: "DELTA"},
		}
	}
	view := func(name, query string, reads ...*metadatapb.DependencyColumn) *metadatapb.ViewMetadata {
		return &metadatapb.ViewMetadata{
			Name: name, Comment: "about " + name, Columns: columns, Definition: query, DependencyColumns: reads,
			Databricks: &metadatapb.DatabricksTableMetadata{MetricView: name == "metric"},
		}
	}
	counted := table("b")
	counted.RowCount, counted.DataSize = 7000, 2358
	want := &metadatapb.DatabaseSchemaMetadata{Name: "cat", Schemas: []*metadatapb.SchemaMetadata{
		{Name: "empty"},
		{Name: "information_schema", Views: []*metadatapb.ViewMetadata{{Name: "tables", Definition: "SELECT 1", Comment: "about tables", Columns: columns}}},
		{Name: "other", Views: []*metadatapb.ViewMetadata{view("twice", "SELECT 1")}},
		{
			Name: "sch",
			Tables: []*metadatapb.TableMetadata{
				counted, table("clone"),
				table("m", primaryKey("m_pk", true, "a")),
				table("twice"),
			},
			ExternalTables: []*metadatapb.ExternalTableMetadata{
				{Name: "external", Comment: "about external", Columns: typed, Location: "s3://bucket/it's", Databricks: &metadatapb.DatabricksTableMetadata{Format: "DELTA"}},
				{Name: "files", Comment: "about files", Columns: typed, Location: "s3://bucket/files", Databricks: &metadatapb.DatabricksTableMetadata{
					Format: "PARQUET", ReaderOptions: map[string]string{"mergeSchema": "true"},
				}},
			},
			Views: []*metadatapb.ViewMetadata{
				view("metric", "\nsource: m\njoins:\n  - name: j\n    source: sch.b\n",
					&metadatapb.DependencyColumn{Schema: "other", Table: "m"}, &metadatapb.DependencyColumn{Schema: "sch", Table: "b"}),
				view("z_view", "SELECT * FROM `cat`.`other`.`t` JOIN `cat`.`sch`.`m`",
					&metadatapb.DependencyColumn{Schema: "other", Table: "t"}, &metadatapb.DependencyColumn{Schema: "sch", Table: "m"}),
			},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{
				{
					Name: "mv", Comment: "about mv", Columns: typed,
					// Two schemas have a twice, so which one it reads is not known.
					Definition:        "SELECT * FROM `cat`.`sch`.`Z_View` JOIN twice",
					DependencyColumns: []*metadatapb.DependencyColumn{{Schema: "sch", Table: "z_view"}},
					Refresh:           "SCHEDULE EVERY 1 WEEKS",
					Layout:            &metadatapb.TableLayoutMetadata{Properties: map[string]string{"u": "v"}},
					Databricks:        &metadatapb.DatabricksTableMetadata{ClusterByAuto: true},
				},
				{
					Name: "stream", Comment: "about stream", Columns: typed,
					// The listing states no query of it here, and the statement does.
					Definition:        "SELECT * FROM STREAM `cat`.`sch`.`m`",
					DependencyColumns: []*metadatapb.DependencyColumn{{Schema: "sch", Table: "m"}},
					Layout:            &metadatapb.TableLayoutMetadata{PartitionBy: "`b`"},
					Databricks: &metadatapb.DatabricksTableMetadata{
						StreamingTable: true, Expectations: []string{"CONSTRAINT `p` EXPECT (b > 0) ON VIOLATION DROP ROW"},
					},
				},
			},
		},
	}}
	require.Empty(t, cmp.Diff(want, got, protocmp.Transform()))
}

// TestSyncDatabaseOfWhatItCannotRead holds that an object with a clause this
// package does not know keeps its columns and has no layout, so that a dump
// refuses it by name.
func TestSyncDatabaseOfWhatItCannotRead(t *testing.T) {
	w := newFakeCatalog(t)
	const name = "`cat`.`sch`.`mv`"
	w.stated[name] = strings.Replace(w.stated[name], "CLUSTER BY AUTO", "SORTED BY (b)", 1)
	got, err := w.sync("cat")
	require.NoError(t, err)
	view := got.Schemas[3].MaterializedViews[0]
	require.Len(t, view.Columns, 2)
	require.Nil(t, view.Databricks)
	_, err = deparse.DatabaseDefinition(got)
	require.EqualError(t, err, "materialized view "+name+": its definition is not in the metadata, sync the catalog again")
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
	function := catalogapi.FunctionInfo{CatalogName: "cat", SchemaName: "sch", FullDataType: "INT", RoutineDefinition: "a", IsDeterministic: true}
	w.routines = map[string][]catalogapi.FunctionInfo{}
	for i := range count {
		managed.Name, view.Name, function.Name = fmt.Sprintf("t%d", i), fmt.Sprintf("v%d", i), fmt.Sprintf("f%d", i)
		w.routines["sch"] = append(w.routines["sch"], function)
		w.parameters = append(w.parameters, cells("sch", function.Name, "IN", "0", "a", "int", "", ""))
		w.tables["sch"] = append(w.tables["sch"], managed, view)
		w.constraints[managed.Name] = "(" + managed.Name + "_pk,PRIMARY KEY (`a`))"
	}
	got, err := w.sync("cat")
	require.NoError(t, err)
	require.Len(t, got.Schemas[0].Tables, count)
	require.Len(t, got.Schemas[0].Views, count)
	require.Len(t, got.Schemas[0].Functions, count)
	for _, function := range got.Schemas[0].Functions {
		require.Equal(t, "CREATE FUNCTION `cat`.`sch`.`"+function.Name+"`(\n  `a` INT)\nRETURNS INT\nDETERMINISTIC\nRETURN a", function.Definition)
	}
	for _, table := range got.Schemas[0].Tables {
		require.Empty(t, cmp.Diff([]*metadatapb.IndexMetadata{primaryKey(table.Name+"_pk", false, "a")}, table.Indexes, protocmp.Transform()))
	}
	// The catalogs, the schemas, the tables, the functions, the names of the
	// constraints, the constraints of 200 tables at a time, the parameters, and
	// the system's functions.
	require.Equal(t, 10, w.requests)
	require.Len(t, w.statements, 6)
}

func TestSyncDatabaseKeepsRoutines(t *testing.T) {
	const session = `{"catalogAndNamespace.part.0":"cat","catalogAndNamespace.part.1":"sch"`
	w := newFakeCatalog(t)
	routine := func(name, returns, body, properties string) catalogapi.FunctionInfo {
		return catalogapi.FunctionInfo{
			CatalogName: "cat", SchemaName: "sch", Name: name, FullDataType: returns, RoutineDefinition: body,
			RoutineBody: catalogapi.FunctionInfoRoutineBodySql, SecurityType: catalogapi.FunctionInfoSecurityTypeDefiner,
			IsDeterministic: returns != "VOID", Properties: session + properties + "}",
		}
	}
	external := func(name, body, properties string) catalogapi.FunctionInfo {
		info := routine(name, "STRING", body, properties)
		info.RoutineBody, info.ExternalLanguage, info.IsDeterministic = catalogapi.FunctionInfoRoutineBodyExternal, "Python", false
		return info
	}
	rows := routine("rows", "(id INT)", "SELECT id FROM m, other.twice WHERE id < n", "")
	rows.DataType = catalogapi.ColumnTypeNameTableType
	random := routine("random", "DOUBLE", "rand()", `,"collation":"UTF8_LCASE"`)
	random.IsDeterministic, random.Comment = false, "it's"
	pandas := external("pandas", "x = '$$'", `,"pythonUDF.handler":"h"`)
	pandas.ParameterStyle, pandas.IsDeterministic = "P", true
	invoker := routine("invoker", "VOID", "BEGIN SELECT scalar(1) FROM m; END", "")
	invoker.SecurityType, invoker.ExternalLanguage, invoker.Comment = "INVOKER", "SQL", "p"
	w.routines = map[string][]catalogapi.FunctionInfo{"sch": {
		rows, random, pandas, invoker,
		external("python", "\nreturn a", `,"environment.dependencies":"[\"a\"]","environment.internal_environment_version":"5"`),
		routine("browsed", "INT", "", ""),
		external("unknown", "x", `,"environment.new_clause":"s"`),
		routine("bare", "BIGINT", "(SELECT max(id) FROM m)", ""),
		routine("scalar", "BIGINT", "((SELECT max(id) FROM m))", ""),
		routine("abs", "INT", "abs(a) + scalar(a) + sch.scalar(a) + other.scalar(a)", ""),
		routine("structs", "VOID", "BEGIN INSERT INTO m SELECT abs(1) FROM temporary; CALL abs(1); CALL invoker(); END", ""),
	}}
	w.parameters = [][]*string{
		cells("sch", "abs", "IN", "0", "a", "decimal(12,2)", "scalar(1)", "the 'a'"),
		cells("sch", "abs", "IN", "1", "b c", "map<string collate UTF8_LCASE,int>", "", ""),
		cells("sch", "rows", "IN", "0", "n", "int", "", ""),
		cells("sch", "rows", "COLUMN", "0", "id", "int", "", "c"),
		cells("sch", "structs", "IN", "0", "a", "struct<x y:int>", "", ""),
	}
	// A view and a materialized view call them too.
	w.tables["sch"][0].ViewDefinition = "SELECT abs(1), sch.abs(2), scalar(3)"
	w.tables["sch"][0].Properties["view.catalogAndNamespace.part.1"] = "sch"

	got, err := w.sync("cat")
	require.NoError(t, err)
	schema := got.Schemas[3]
	definitions := map[string]string{}
	for _, function := range schema.Functions {
		definitions[function.Name] = function.Definition
	}
	create := func(name string) string { return "CREATE FUNCTION `cat`.`sch`.`" + name + "`" }
	require.Equal(t, map[string]string{
		"abs":     create("abs") + "(\n  `a` DECIMAL(12,2) DEFAULT `cat`.`sch`.`scalar`(1) COMMENT 'the \\'a\\'',\n  `b c` MAP<STRING COLLATE UTF8_LCASE,INT>)\nRETURNS INT\nDETERMINISTIC\nRETURN abs(a) + `cat`.`sch`.`scalar`(a) + `cat`.`sch`.`scalar`(a) + other.scalar(a)",
		"pandas":  create("pandas") + "()\nRETURNS STRING\nLANGUAGE PYTHON\nPARAMETER STYLE PANDAS\nHANDLER 'h'\nDETERMINISTIC\nAS $body$x = '$$'$body$",
		"python":  create("python") + "()\nRETURNS STRING\nLANGUAGE PYTHON\nNOT DETERMINISTIC\nENVIRONMENT (dependencies = '[\"a\"]')\nAS $$\nreturn a$$",
		"browsed": "",
		"unknown": "",
		"bare":    create("bare") + "()\nRETURNS BIGINT\nDETERMINISTIC\nRETURN SELECT max(id) FROM `cat`.`sch`.`m`",
		"random":  create("random") + "()\nRETURNS DOUBLE\nNOT DETERMINISTIC\nCOMMENT 'it\\'s'\nDEFAULT COLLATION UTF8_LCASE\nRETURN rand()",
		"rows":    create("rows") + "(\n  `n` INT)\nRETURNS TABLE (\n  `id` INT COMMENT 'c')\nDETERMINISTIC\nRETURN SELECT id FROM `cat`.`sch`.`m`, `cat`.`other`.`twice` WHERE id < n",
		"scalar":  create("scalar") + "()\nRETURNS BIGINT\nDETERMINISTIC\nRETURN (SELECT max(id) FROM `cat`.`sch`.`m`)",
	}, definitions)
	require.Equal(t, "abs(DECIMAL(12,2), MAP<STRING COLLATE UTF8_LCASE,INT>)", schema.Functions[0].Signature)
	require.Equal(t, "it's", schema.Functions[5].Comment)
	require.Empty(t, cmp.Diff([]*metadatapb.ProcedureMetadata{
		{Name: "invoker", Signature: "invoker()", Comment: "p", Definition: "CREATE PROCEDURE `cat`.`sch`.`invoker`()\nLANGUAGE SQL\nSQL SECURITY INVOKER\nCOMMENT 'p'\nAS BEGIN SELECT scalar(1) FROM m; END"},
		{Name: "structs", Signature: "structs(STRUCT<`x y`: INT NOT NULL>, BIGINT)", Definition: "CREATE PROCEDURE `cat`.`sch`.`structs`(\n  `a` STRUCT<`x y`: INT NOT NULL> DEFAULT NULL COMMENT 'it\\'s',\n  OUT `b` BIGINT)\nLANGUAGE SQL\nSQL SECURITY DEFINER\nAS BEGIN INSERT INTO `cat`.`sch`.`m` SELECT abs(1) FROM temporary; CALL `cat`.`sch`.`abs`(1); CALL `cat`.`sch`.`invoker`(); END"},
	}, schema.Procedures, protocmp.Transform()))
	require.Equal(t, "SELECT abs(1), `cat`.`sch`.`abs`(2), `cat`.`sch`.`scalar`(3)", schema.Views[1].Definition)
}

// TestRoutineNameOfAnotherCatalog names routines as a session on a catalog that
// is not the one synced does.
func TestRoutineNameOfAnotherCatalog(t *testing.T) {
	listed := &listedCatalog{routineSchemas: map[string][]string{"g": {"s"}}, builtins: map[string]bool{"abs": true}}
	for _, tc := range []struct{ name, want []string }{
		{[]string{"s", "g"}, []string{"source", "s", "g"}},
		{[]string{"s", "unknown"}, []string{"source", "s", "unknown"}},
		{[]string{"builtin", "abs"}, nil},
		{[]string{"SESSION", "g"}, nil},
		{[]string{"g"}, nil},
	} {
		require.Equal(t, tc.want, listed.routineName("cat", "source", "s", false, parser.NameFunction, tc.name), tc.name)
	}
	require.Nil(t, listed.routineName("cat", "", "", false, parser.NameFunction, []string{"s", "g"}))
}

func primaryKey(name string, rely bool, columns ...string) *metadatapb.IndexMetadata {
	return &metadatapb.IndexMetadata{Name: name, Primary: true, Unique: true, Visible: true, IsConstraint: true, Expressions: columns, Rely: rely}
}

func TestParseConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, information string
		names             []string
		want              *tableKeys
	}{
		{
			name:        "a name with a comma that starts with another's, and a column with a parenthesis",
			information: "Comment: \nTable Constraints: [(p,no)]\nTable Constraints: [(p,1,PRIMARY KEY (`a)`, `b`) RELY), (p,FOREIGN KEY (`a`) REFERENCES `c`.`s`.`t` (`x`))]\nSchema: root",
			names:       []string{"p", "p,1"},
			want: &tableKeys{
				indexes: []*metadatapb.IndexMetadata{primaryKey("p,1", true, "a)", "b")},
				foreignKeys: []*metadatapb.ForeignKeyMetadata{
					{Name: "p", Columns: []string{"a"}, ReferencedDatabase: "c", ReferencedSchema: "s", ReferencedTable: "t", ReferencedColumns: []string{"x"}},
				},
			},
		},
		{name: "none stated", information: "Owner: o\n", names: []string{"p"}},
		{name: "one more than is known", information: "\nTable Constraints: [(p,PRIMARY KEY (`a`)), (q,FOREIGN KEY (`a`))]", names: []string{"p"}},
		{name: "one of another name", information: "\nTable Constraints: [(q,PRIMARY KEY (`a`))]", names: []string{"p"}},
		{name: "a word it does not know", information: "\nTable Constraints: [(p,PRIMARY KEY (`a`) ENFORCED)]", names: []string{"p"}},
		{name: "cut short", information: "\nTable Constraints: [(p,PRIMARY KEY (`a`", names: []string{"p"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Empty(t, cmp.Diff(tc.want, parseConstraints(tc.information, tc.names), cmp.AllowUnexported(tableKeys{}), protocmp.Transform()))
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
