package driver

import (
	"cmp"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestReadStatedTable reads statements as GET_DDL wrote them on Snowflake
// 10.44.109, but for the clauses of accounts omni has none of.
func TestReadStatedTable(t *testing.T) {
	number := func(name string) *metadatapb.ColumnMetadata {
		return &metadatapb.ColumnMetadata{Name: name, Type: "NUMBER(38,0)"}
	}
	computed := func(name string) *metadatapb.ColumnMetadata {
		return &metadatapb.ColumnMetadata{Name: name, Type: "TEXT(16777216)", Generation: &metadatapb.GenerationMetadata{Expression: "x"}}
	}
	for _, tc := range []struct {
		name, statement string
		columns         []*metadatapb.ColumnMetadata
		keys            []*metadatapb.ForeignKeyMetadata
		// authored is the statement SHOW states, if not the same.
		authored string
		// shown are the types SHOW COLUMNS states, by column.
		shown     map[string]string
		partition string
		options   []string
		query     string
		// types are the declared types.
		types   []string
		omitted bool
		err     string
	}{
		{
			name: "an external table",
			statement: `create or replace external table D.PUBLIC.E1(
	P VARCHAR(16777216) AS (SPLIT_PART(METADATA$FILENAME, '/', 1)) NOT NULL,
	"c d" NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))) NOT NULL COMMENT 'e''e',
	constraint PK primary key (P))
partition by (P)
location=@D.PUBLIC.STG/a/b/
refresh_on_create=false
auto_refresh=false
file_format=(TYPE=csv FIELD_DELIMITER='\t' SKIP_HEADER=1 NULL_IF=('a', 'b''c'))
COMMENT='x''y'
;`,
			columns:   []*metadatapb.ColumnMetadata{number("VALUE"), computed("P"), computed("c d")},
			partition: "PARTITION BY (P)",
			options:   []string{"LOCATION=@D.PUBLIC.STG/a/b/", "refresh_on_create=false", "auto_refresh=false", `file_format=(TYPE=csv FIELD_DELIMITER='\t' SKIP_HEADER=1 NULL_IF=('a', 'b''c'))`},
		},
		{
			name: "an external table of a Delta table",
			statement: `create or replace external table D.PUBLIC.E3
location=@D.PUBLIC.STG/
refresh_on_create=false
auto_refresh=false
file_format=(TYPE=parquet NULL_IF=())
table_format=DELTA
;`,
			options: []string{"LOCATION=@D.PUBLIC.STG/", "refresh_on_create=false", "auto_refresh=false", "file_format=(TYPE=parquet NULL_IF=())", "table_format=DELTA"},
		},
		{
			name: "an external table with a foreign key to quoted columns",
			statement: `create or replace external table C(
	"c d" NUMBER(38,0) AS (TO_NUMBER(GET(VALUE, 'c1'))),
	constraint "n m" foreign key ("c d", "e,f", "g)h") references D.PUBLIC.P(c d,e,f,g)h))
location=@B/none/
file_format=(TYPE=csv)
;`,
			columns: []*metadatapb.ColumnMetadata{computed("c d")},
			keys:    []*metadatapb.ForeignKeyMetadata{{ReferencedSchema: "PUBLIC", ReferencedTable: "P", ReferencedColumns: []string{"c d", "e,f", "g)h"}}},
			options: []string{"LOCATION=@B/none/", "file_format=(TYPE=csv)"},
		},
		{
			name: "an external table with partitions of its user's",
			statement: `create or replace external table D.PUBLIC.E2(
	P VARCHAR(16777216) AS (CAST(GET(PARSE_JSON(METADATA$EXTERNAL_TABLE_PARTITION), 'P') AS VARCHAR)))
partition by (P)
location=@D.PUBLIC.STG/
pattern='.*x'
file_format=FF
partition_type=USER_SPECIFIED
;`,
			columns:   []*metadatapb.ColumnMetadata{computed("P")},
			partition: "PARTITION BY (P)",
			options:   []string{"LOCATION=@D.PUBLIC.STG/", "pattern='.*x'", "file_format=FF", "partition_type=USER_SPECIFIED"},
		},
		{
			name: "a dynamic table",
			statement: `create or replace dynamic table D.PUBLIC.D1(
	ID WITH TAG (D.PUBLIC.TG='2') COMMENT 'it''s',
	"b c" WITH TAG (D.PUBLIC.TG='x')
) WITH TAG (D.PUBLIC.TG='1')
 target_lag = '7 days' refresh_mode = FULL initialize = ON_SCHEDULE warehouse = OMNI_WH
 COMMENT='c ''1'''
 cluster by (ID) as select ID, "b c" from BASE -- end
;`,
			columns: []*metadatapb.ColumnMetadata{number("ID"), number("b c")},
			options: []string{"target_lag = '7 days'", "refresh_mode = FULL", "initialize = ON_SCHEDULE", "warehouse = OMNI_WH"},
			query:   `select ID, "b c" from BASE -- end`,
		},
		{
			name: "a dynamic table with frozen rows",
			statement: `create or replace transient dynamic table D.PUBLIC.D3(
	ID,
	D
) refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH initialization_warehouse = OMNI_WH scheduler = DISABLE FROZEN WHERE ((D < '2020-01-01') OR (ID = 2))
 as with Q as (select 1 as ID) select ID, D from BASE;`,
			columns: []*metadatapb.ColumnMetadata{number("ID"), number("D")},
			options: []string{"refresh_mode = AUTO", "initialize = ON_SCHEDULE", "warehouse = OMNI_WH", "initialization_warehouse = OMNI_WH", "scheduler = DISABLE", "FROZEN WHERE ((D < '2020-01-01') OR (ID = 2))"},
			query:   "with Q as (select 1 as ID) select ID, D from BASE",
		},
		{
			name:     "a dynamic Iceberg table",
			authored: "create dynamic iceberg table D4 (ID int not null) require user external_volume='SNOWFLAKE_MANAGED' catalog='SNOWFLAKE' lag = 'DOWNSTREAM' refresh_mode = 'AUTO' initialize = 'ON_SCHEDULE' warehouse = OMNI_WH as (select ID from BASE)",
			columns:  []*metadatapb.ColumnMetadata{number("ID")},
			types:    []string{"int"},
			statement: `create or replace dynamic iceberg table D.PUBLIC.D4(
	ID
) target_lag = 'DOWNSTREAM' refresh_mode = AUTO initialize = ON_SCHEDULE warehouse = OMNI_WH external_volume = 'SNOWFLAKE_MANAGED'  catalog = 'SNOWFLAKE'  ICEBERG_VERSION = 2 
 as (select ID from BASE);`,
			options: []string{"target_lag = 'DOWNSTREAM'", "refresh_mode = AUTO", "initialize = ON_SCHEDULE", "warehouse = OMNI_WH", "external_volume = 'SNOWFLAKE_MANAGED'", "catalog = 'SNOWFLAKE'", "ICEBERG_VERSION = 2", "REQUIRE USER"},
			query:   "(select ID from BASE)",
		},
		{
			name:      "a dynamic table another user refreshes",
			statement: `create dynamic table D.S.T(ID) target_lag = '1 day' warehouse = W execute as user "u" use secondary roles A, "b" as select 1 as ID`,
			columns:   []*metadatapb.ColumnMetadata{number("ID")},
			options:   []string{"target_lag = '1 day'", "warehouse = W", `EXECUTE AS USER "u" USE SECONDARY ROLES A, "b"`},
			query:     "select 1 as ID",
		},
		{
			name: "an Iceberg table",
			statement: `create or replace ICEBERG TABLE D.PUBLIC.I8 (
	ID DECIMAL(10, 0),
	O OBJECT(a INT, b c ARRAY(DECIMAL(10, 0)), D E OBJECT(f,g LONG, it's STRING)) NOT NULL COMMENT 'c',
	M MAP(STRING, INT),
	"select" INT DEFAULT 1,
	constraint K unique (ID),
	check (ID > 0)
)
 PARTITION BY ("select", BUCKET(4, ID), TRUNCATE(3, ID))COMMENT='ice'
 ERROR_LOGGING = true 

 EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'
 ICEBERG_VERSION = 3
 CATALOG = 'SNOWFLAKE';`,
			columns: []*metadatapb.ColumnMetadata{number("ID"), number("O"), number("M"), number("select")},
			shown: map[string]string{
				"O": `{"type":"OBJECT","nullable":false,"fields":[{"fieldName":"a","fieldType":{"type":"FIXED","precision":10,"scale":0,"nullable":false}},{"fieldName":"b c","fieldType":{"type":"ARRAY","nullable":true,"elementType":{"type":"FIXED","precision":10,"scale":0,"nullable":true}}},{"fieldName":"D E","fieldType":{"type":"OBJECT","nullable":true,"fields":[{"fieldName":"f,g","fieldType":{"type":"FIXED","precision":19,"scale":0,"nullable":true}},{"fieldName":"it's","fieldType":{"type":"TEXT","nullable":true}}]}}]}`,
				"M": `{"type":"MAP","nullable":true,"keyType":{"type":"TEXT","nullable":false},"valueType":{"type":"FIXED","precision":10,"scale":0,"nullable":true}}`,
			},
			partition: `PARTITION BY ("select", BUCKET(4, ID), TRUNCATE(3, ID))`,
			options:   []string{"EXTERNAL_VOLUME = 'SNOWFLAKE_MANAGED'", "ICEBERG_VERSION = 3", "CATALOG = 'SNOWFLAKE'"},
			types:     []string{"DECIMAL(10, 0)", `OBJECT("a" INT NOT NULL, "b c" ARRAY(DECIMAL(10, 0)), "D E" OBJECT("f,g" LONG, "it's" STRING))`, "MAP(STRING, INT)", "INT"},
		},
		{
			name:      "an Iceberg table of an external catalog",
			statement: "create ICEBERG TABLE D.S.T EXTERNAL_VOLUME = 'V' CATALOG = 'GLUE' CATALOG_TABLE_NAME = 't';",
			columns:   []*metadatapb.ColumnMetadata{number("ID")},
			options:   []string{"EXTERNAL_VOLUME = 'V'", "CATALOG = 'GLUE'", "CATALOG_TABLE_NAME = 't'"},
			omitted:   true,
		},
		{
			name: "an interactive table",
			statement: `create or replace INTERACTIVE TABLE D.PUBLIC.N4 cluster by (ID)(
	ID NUMBER(38,0) NOT NULL,
	B OBJECT(b c NUMBER(38,0), x NUMBER(38,0)) NOT NULL,
	E NUMBER(38,0) autoincrement start 3 increment 4 noorder,
	primary key (ID)
)COMMENT='i'
;`,
			columns: []*metadatapb.ColumnMetadata{number("ID"), number("B")},
			shown:   map[string]string{"B": `{"type":"OBJECT","nullable":false,"fields":[{"fieldName":"b c","fieldType":{"type":"FIXED","nullable":true}},{"fieldName":"x","fieldType":{"type":"FIXED","nullable":true}}]}`},
		},
		{
			name: "an interactive table with a query",
			statement: `create or replace interactive table D.PUBLIC.N2(
	ID
) target_lag = '7 days' warehouse = OMNI_WH
 cluster by (ID) as select ID from BASE;`,
			authored: "create  dynamic table N2 (ID number(5,0) not null) cluster by (ID) lag = '7 days' refresh_mode = 'AUTO' initialize = 'ON_CREATE' warehouse = OMNI_WH as select ID from BASE",
			columns:  []*metadatapb.ColumnMetadata{number("ID")},
			options:  []string{"target_lag = '7 days'", "warehouse = OMNI_WH"},
			query:    "select ID from BASE",
			types:    []string{"NUMBER(38,0)"},
		},
		{name: "a column the catalog lacks", statement: "create external table D.S.T(P INT AS (1)) location=@S file_format=F", columns: []*metadatapb.ColumnMetadata{number("P")}, err: "it has the clause a column the catalog does not state"},
		{name: "an interactive table with frozen rows", statement: "create interactive table D.S.T(FROZEN) target_lag = '1 day' warehouse = W frozen where (FROZEN < 1) cluster by (FROZEN) as select 1 as FROZEN", err: "it has the clause FROZEN WHERE"},
		{name: "a refresh by a statement", statement: "create dynamic table D.S.T target_lag = '1 day' warehouse = W refresh using (insert into self select 1)", err: "it has the clause REFRESH USING"},
		{name: "a type the catalog does not state", statement: "create iceberg table D.S.T (\n\tO OBJECT(a INT)\n) CATALOG = 'SNOWFLAKE'", columns: []*metadatapb.ColumnMetadata{number("O")}, shown: map[string]string{"O": `{"type":"OBJECT","fields":[{"fieldName":"b","fieldType":{"type":"FIXED"}}]}`}, err: "the type of its column O is not the catalog's"},
		{name: "a policy the role does not see", statement: "create dynamic table D.S.T(A WITH MASKING POLICY #UNKNOWN_POLICY) target_lag = '1 day' warehouse = W as select 1", err: "expected identifier"},
		{name: "a table of another kind", statement: "create view V as select 1", err: "it does not create a table"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table := &statedTable{table: &metadatapb.TableMetadata{Columns: tc.columns, ForeignKeys: tc.keys}, statement: tc.statement, shown: map[string]*shownType{}, spelled: map[string]bool{}}
			for name, stated := range tc.shown {
				table.shown[name] = &shownType{}
				require.NoError(t, json.Unmarshal([]byte(stated), table.shown[name]))
			}
			table.authored = cmp.Or(tc.authored, tc.statement)
			err := table.read()
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.partition, table.table.PartitionBy)
			require.Equal(t, tc.options, table.table.Clauses)
			require.Equal(t, tc.query, table.table.Query)
			require.Equal(t, tc.omitted, table.table.ColumnsOmitted)
			var types []string
			for _, column := range tc.columns {
				if column.DeclaredType != "" {
					types = append(types, column.DeclaredType)
				}
			}
			require.Equal(t, tc.types, types)
		})
	}
}

// TestReadStatedWithoutClauses leaves a table without clauses when the role may
// not read its statement or the sync does not, and keeps no statement.
func TestReadStatedWithoutClauses(t *testing.T) {
	s := &databaseSync{Driver: &Driver{databaseName: "D"}, stated: map[tableKey]*statedTable{}}
	hidden := &metadatapb.TableMetadata{Clauses: []string{"CLUSTER BY (A)"}}
	unread := &metadatapb.TableMetadata{Clauses: []string{"CLUSTER BY (A)"}}
	external := &metadatapb.ExternalTableMetadata{}
	s.state(tableKey{schema: "S", table: "A"}, hidden, nil)
	s.state(tableKey{schema: "S", table: "B"}, unread, nil)
	s.state(tableKey{schema: "S", table: "C"}, &metadatapb.TableMetadata{}, external)
	*s.defined[1].definition = "create gizmo table D.S.B over D.S.C"
	*s.defined[2].definition = "create external table D.S.C partition by (P) location=@S file_format=F"
	s.readStated(t.Context())
	require.Empty(t, hidden.Clauses)
	require.Empty(t, unread.Clauses)
	require.Equal(t, "PARTITION BY (P)", external.PartitionBy)
	require.Equal(t, []string{"LOCATION=@S", "file_format=F"}, external.Clauses)
	require.Empty(t, s.stated[tableKey{schema: "S", table: "B"}].statement)
}

// TestReadQuery keeps a view's query and drops the rest of its CREATE.
func TestReadQuery(t *testing.T) {
	s := &databaseSync{Driver: &Driver{databaseName: "D"}}
	for _, tc := range []struct {
		statement   string
		secure      bool
		query, kind string
	}{
		{"\ncreate or replace recursive view V (N) copy grants comment='as' as select 1 as N -- one\n;", true, "select 1 as N -- one", "SECURE RECURSIVE VIEW"},
		{"create view V as select 1", false, "select 1", ""},
		{"", true, "", "SECURE VIEW"},
		{"create gizmo V", false, "", ""},
	} {
		query, kind := s.readQuery(t.Context(), "S", "V", tc.statement, tc.secure, "VIEW")
		require.Equal(t, tc.query, query)
		require.Equal(t, tc.kind, kind)
	}
}
