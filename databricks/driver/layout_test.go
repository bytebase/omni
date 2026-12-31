package driver

import (
	"testing"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestReadLayout reads what the pinned workspace's SHOW CREATE TABLE answered,
// but for the external table, which that workspace has no storage for: its clauses
// are the ones of
// https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-syntax-ddl-create-table-using
func TestReadLayout(t *testing.T) {
	typed := func(name, typeText string) *metadatapb.ColumnMetadata {
		return &metadatapb.ColumnMetadata{Name: name, Nullable: true, Databricks: &metadatapb.DatabricksColumnMetadata{Type: typeText}}
	}
	id := typed("id", "BIGINT")
	id.Nullable, id.Comment = false, "x"
	region := typed("region", "STRING COLLATE UTF8_BINARY")
	region.Default = "'q'"
	region.Databricks.Mask = &metadatapb.DatabricksPolicyMetadata{Function: "workspace.s.m1", Arguments: []string{"id", "'k'"}}
	for _, tc := range []struct {
		name, statement string
		want            *objectLayout
	}{
		{
			name: "a streaming table",
			statement: "CREATE STREAMING TABLE `workspace`.`s`.`st` (\n  id BIGINT NOT NULL COMMENT 'x',\n  region STRING COLLATE UTF8_BINARY DEFAULT 'q' MASK `workspace`.`s`.`m1` USING COLUMNS(id, 'k'),\n" +
				"  CONSTRAINT p EXPECT (id > 0) ON VIOLATION FAIL UPDATE,\n  CONSTRAINT `q r` EXPECT (NOT (region = ')')),\n  CONSTRAINT `st_pk` PRIMARY KEY (`id`))\n" +
				"COMMENT 'cc'\nTBLPROPERTIES (\n  'u' = 'it\\'s')\nSCHEDULE EVERY 1 WEEKS\nWITH ROW FILTER `workspace`.`s`.`f1` ON (id, 'k')\nCLUSTER BY (region, s.`x y`)\nAS SELECT id, region -- AS\nFROM STREAM src\n",
			want: &objectLayout{
				refresh: "SCHEDULE EVERY 1 WEEKS", query: "SELECT id, region -- AS\nFROM STREAM src",
				columns:    []*metadatapb.ColumnMetadata{id, region},
				properties: map[string]string{"u": "it's"}, sortingKeys: []string{"`region`", "`s`.`x y`"},
				keys: tableKeys{indexes: []*metadatapb.IndexMetadata{
					{Name: "st_pk", Primary: true, Unique: true, Visible: true, IsConstraint: true, Expressions: []string{"id"}},
				}},
				table: &metadatapb.DatabricksTableMetadata{
					StreamingTable: true,
					RowFilter:      &metadatapb.DatabricksPolicyMetadata{Function: "workspace.s.f1", Arguments: []string{"id", "'k'"}},
					Expectations:   []string{"CONSTRAINT `p` EXPECT (id > 0) ON VIOLATION FAIL UPDATE", "CONSTRAINT `q r` EXPECT (NOT (region = ')'))"},
				},
			},
		},
		{
			name: "a materialized view on a cron, with names that are keywords",
			statement: "CREATE MATERIALIZED VIEW `workspace`.`s`.`mv` (\n  as INT,\n  constraint STRUCT<q: INT, comment: ARRAY<STRUCT<a: INT NOT NULL COMMENT 'c'>>>,\n  `a-b` DECIMAL(12,2))\n" +
				"PARTITIONED BY (`a-b`, order)\nSCHEDULE CRON '0 0 0 1 1 ? 2099' AT TIME ZONE 'Etc/UTC'\nAS WITH a AS (SELECT 1 AS x) SELECT x FROM a",
			want: &objectLayout{
				refresh: "SCHEDULE CRON '0 0 0 1 1 ? 2099' AT TIME ZONE 'Etc/UTC'", query: "WITH a AS (SELECT 1 AS x) SELECT x FROM a",
				columns: []*metadatapb.ColumnMetadata{
					typed("as", "INT"), typed("constraint", "STRUCT<q: INT, comment: ARRAY<STRUCT<a: INT NOT NULL COMMENT 'c'>>>"), typed("a-b", "DECIMAL(12,2)"),
				},
				partitionBy: "`a-b`, `order`", table: &metadatapb.DatabricksTableMetadata{},
			},
		},
		{
			name:      "a materialized view on updates",
			statement: "CREATE MATERIALIZED VIEW c.s.mv\nTRIGGER ON UPDATE AT MOST EVERY INTERVAL 86400 SECOND\nCLUSTER BY AUTO\nAS SELECT 1",
			want: &objectLayout{
				refresh: "TRIGGER ON UPDATE AT MOST EVERY INTERVAL 86400 SECOND", query: "SELECT 1",
				table: &metadatapb.DatabricksTableMetadata{ClusterByAuto: true},
			},
		},
		{
			name:      "an external table",
			statement: "CREATE TABLE c.s.e (\n  a INT)\nUSING csv\nOPTIONS (\n  'header' = 'true',\n  sep '\\t')\nPARTITIONED BY (a)\nDEFAULT COLLATION UTF8_LCASE\nLOCATION 's3://b/e'",
			want: &objectLayout{
				columns:     []*metadatapb.ColumnMetadata{typed("a", "INT")},
				partitionBy: "`a`", location: "s3://b/e",
				table: &metadatapb.DatabricksTableMetadata{
					Format: "CSV", ReaderOptions: map[string]string{"header": "true", "sep": "\t"}, Collation: "UTF8_LCASE",
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readLayout(tc.statement)
			require.NoError(t, err)
			require.Empty(t, cmp.Diff(tc.want, got, cmp.AllowUnexported(objectLayout{}, tableKeys{}), protocmp.Transform()))
			// A statement cut anywhere is an error or another statement, not a panic.
			for end := range len(tc.statement) {
				require.NotPanics(t, func() { _, _ = readLayout(tc.statement[:end]) })
			}
		})
	}
}

// TestReadLayoutRefuses holds that what the reader does not know is an error, so
// that no dump leaves it out.
func TestReadLayoutRefuses(t *testing.T) {
	for _, statement := range []string{
		"",
		"CREATE",
		"CREATE VIEW c.s.v AS SELECT 1",
		"CREATE TABLE",
		"CREATE TABLE t (",
		"CREATE TABLE t (a",
		"CREATE TABLE t (a)",
		"CREATE TABLE t (a INT",
		"CREATE TABLE t (a INT,)",
		"CREATE TABLE t (a INT INVISIBLE NOT NULL HIDDEN)",
		"CREATE TABLE t (a INT DEFAULT",
		"CREATE TABLE t (a INT NOT NULL INVISIBLE)",
		"CREATE TABLE t (a INT GENERATED ALWAYS AS ROW START)",
		"CREATE TABLE t (a INT GENERATED ALWAYS AS IDENTITY (START WITH 1))",
		"CREATE TABLE t (a INT GENERATED ALWAYS AS (1",
		"CREATE TABLE t (a INT, CHECK (a > 0))",
		"CREATE TABLE t (a INT, PRIMARY KEY (a) DEFERRABLE)",
		"CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES c.s.t)",
		"CREATE TABLE t (a INT) CLUSTERED BY (a) INTO 4 BUCKETS",
		"CREATE TABLE t (a INT) USING delta USING csv",
		"CREATE TABLE t (a INT) PARTITIONED BY (bucket(4, a))",
		"CREATE TABLE t (a INT) TBLPROPERTIES ('a' = )",
		"CREATE TABLE t (a INT) COMMENT",
		"CREATE TABLE t (a INT) WITH",
		"CREATE STREAMING TABLE t (a INT) FLOW AUTO CDC FROM STREAM s KEYS (a)",
		"CREATE MATERIALIZED VIEW t SCHEDULE EVERY WEEK AS SELECT 1",
		"CREATE MATERIALIZED VIEW t SCHEDULE HOURLY AS SELECT 1",
	} {
		_, err := readLayout(statement)
		require.Error(t, err, statement)
	}
}

// TestCompleteRefuses holds that a statement that says something else than the
// listing, or too little, makes no layout.
func TestCompleteRefuses(t *testing.T) {
	column := catalogapi.ColumnInfo{Name: "a", TypeJson: `{"name":"a","type":"integer","nullable":true,"metadata":{}}`}
	unknown := catalogapi.ColumnInfo{Name: "a", TypeJson: `{"name":"a","type":"new","nullable":true,"metadata":{}}`}
	info := func(tableType catalogapi.TableType, column catalogapi.ColumnInfo) *catalogapi.TableInfo {
		return &catalogapi.TableInfo{TableType: tableType, Columns: []catalogapi.ColumnInfo{column}, Properties: map[string]string{}}
	}
	policy := info(catalogapi.TableTypeMaterializedView, column)
	policy.Properties["spark.internal.materialized_view.refresh_policy"] = "Sometimes"
	for _, tc := range []struct {
		statement, want string
		info            *catalogapi.TableInfo
	}{
		{"CREATE TABLE t (a NEW) USING delta", "", info(catalogapi.TableTypeManaged, unknown)},
		{"CREATE TABLE t (a INT, b INT) USING delta", "it states 2 columns of 1", info(catalogapi.TableTypeManaged, column)},
		{"CREATE TABLE t (b INT) USING delta", `it states column "a" as "b"`, info(catalogapi.TableTypeManaged, column)},
		{"CREATE TABLE t (a INT)", "it states no format", info(catalogapi.TableTypeManaged, column)},
		{"CREATE TABLE t (a INT) USING csv", "it states no location", info(catalogapi.TableTypeExternal, column)},
		{"CREATE STREAMING TABLE t (a INT) AS SELECT 1", "it is not the statement of a table", info(catalogapi.TableTypeManaged, column)},
		// What the server answers of a table that FLOW fills.
		{"CREATE STREAMING TABLE t (a INT)\nAS \n", "it states no query", info(catalogapi.TableTypeStreamingTable, column)},
		{"CREATE MATERIALIZED VIEW t (a INT) AS SELECT 1", `unknown refresh policy "Sometimes"`, policy},
	} {
		stated, err := readLayout(tc.statement)
		require.NoError(t, err, tc.statement)
		columns := convertToColumnMetadata(tc.info.Columns)
		err = stated.complete(tc.info, columns)
		if tc.want == "" {
			require.NoError(t, err)
			require.Equal(t, "NEW", columns[0].Databricks.Type)
			continue
		}
		require.EqualError(t, err, tc.want, tc.statement)
	}
}
