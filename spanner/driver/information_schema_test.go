package driver

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/spanner/internal/testcontainer"
)

// documented holds rows of the INFORMATION_SCHEMA tables and columns that the
// reference documents and the pinned emulator does not have, beside the ones
// they need. A table's first row names its columns.
// https://cloud.google.com/spanner/docs/information-schema
var documented = map[string][][]string{
	"SCHEMATA":   {{"SCHEMA_NAME"}, {""}, {"s"}},
	"PLACEMENTS": {{"PLACEMENT_NAME", "IS_DEFAULT"}, {"default", "true"}, {"eu", "false"}},
	"PLACEMENT_OPTIONS": {
		{"PLACEMENT_NAME", "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE"},
		{"default", "instance_partition", "STRING(MAX)", "default"},
		{"eu", "instance_partition", "STRING(MAX)", "eu-partition"},
	},
	"LOCALITY_GROUP_OPTIONS": {
		{"LOCALITY_GROUP_NAME", "OPTION_NAME", "OPTION_VALUE", "IS_INHERITED"},
		{"cold", "ssd_to_hdd_spill_timespan", "10d", "false"},
		{"cold", "storage", "ssd", "false"},
		{"default", "ssd_to_hdd_spill_timespan", "", "false"},
		{"default", "storage", "ssd", "false"},
		{"plain", "storage", "ssd", "true"},
	},
	"TABLES": {
		{"TABLE_SCHEMA", "TABLE_NAME", "TABLE_TYPE"},
		{"", "Docs", "BASE TABLE"}, {"", "Names", "VIEW"}, {"", "Other", "BASE TABLE"},
	},
	"TABLE_OPTIONS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE"},
		{"", "Docs", "locality_group", "STRING", "cold"},
	},
	"COLUMNS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME", "ORDINAL_POSITION", "IS_NULLABLE", "SPANNER_TYPE", "GENERATION_EXPRESSION", "IS_STORED", "IS_HIDDEN"},
		{"", "Docs", "Id", "1", "NO", "INT64", "", "", "false"},
		{"", "Docs", "Owner", "2", "NO", "INT64", "", "", "false"},
		{"", "Docs", "At", "3", "NO", "INT64", "", "", "false"},
		{"", "Docs", "Body", "4", "YES", "STRING(MAX)", "", "", "false"},
		{"", "Docs", "Tokens", "5", "YES", "TOKENLIST", "TOKENIZE_FULLTEXT(Body)", "NO", "true"},
		{"", "Docs", "Next", "6", "YES", "INT64", "ZNext(Id)", "YES", "false"},
		{"", "Docs", "Embedding", "7", "YES", "ARRAY<FLOAT32>(vector_length=>4)", "", "", "false"},
		{"", "Names", "Body", "1", "YES", "STRING(MAX)", "", "", "false"},
		{"", "Other", "Id", "1", "NO", "INT64", "", "", "false"},
	},
	"COLUMN_OPTIONS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME", "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE", "IS_INHERITED"},
		{"", "Docs", "Body", "locality_group", "STRING", "'plain'", "FALSE"},
		{"", "Docs", "Id", "locality_group", "STRING", "'cold'", "TRUE"},
	},
	"TABLE_SYNONYMS": {{"SYNONYM_SCHEMA", "TABLE_SCHEMA", "TABLE_NAME", "SYNONYM_TABLE_NAME"}, {"", "", "Docs", "Papers"}},
	"VIEWS":          {{"TABLE_SCHEMA", "TABLE_NAME", "VIEW_DEFINITION", "SECURITY_TYPE"}, {"", "Names", "SELECT p.Body FROM Papers p", "INVOKER"}},
	"INDEXES": {
		{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "INDEX_TYPE", "IS_UNIQUE", "IS_NULL_FILTERED", "FILTER", "SPANNER_IS_MANAGED", "SEARCH_PARTITION_BY"},
		{"", "Docs", "ByBody", "INDEX", "false", "false", "Body IS NOT NULL", "false", ""},
		{"", "Docs", "ByOwner", "INDEX", "false", "false", "", "false", ""},
		{"", "Docs", "ByTokens", "SEARCH", "true", "false", "", "false", "Owner"},
		{"", "Docs", "ByVector", "VECTOR", "false", "false", "Embedding IS NOT NULL", "false", ""},
		{"", "Docs", "IDX_Docs_Managed", "INDEX", "false", "false", "", "true", ""},
		{"", "Docs", "PRIMARY_KEY", "PRIMARY_KEY", "true", "false", "", "false", ""},
		{"", "Other", "PRIMARY_KEY", "PRIMARY_KEY", "true", "false", "", "false", ""},
	},
	"INDEX_COLUMNS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "ORDINAL_POSITION", "COLUMN_NAME", "COLUMN_ORDERING", "SPANNER_TYPE"},
		{"", "Docs", "ByBody", "1", "Body", "ASC", "STRING(MAX)"},
		{"", "Docs", "ByOwner", "1", "Owner", "ASC", "INT64"},
		{"", "Docs", "ByTokens", "", "Body", "", "STRING(MAX)"},
		{"", "Docs", "ByTokens", "1", "Tokens", "", "TOKENLIST"},
		{"", "Docs", "ByTokens", "2", "Owner", "ASC", "INT64"},
		{"", "Docs", "ByTokens", "3", "At", "DESC", "INT64"},
		{"", "Docs", "ByVector", "1", "Embedding", "", "ARRAY<FLOAT32>(vector_length=>4)"},
		{"", "Docs", "IDX_Docs_Managed", "1", "Owner", "ASC", "INT64"},
		{"", "Docs", "PRIMARY_KEY", "1", "Id", "ASC", "INT64"},
		{"", "Other", "PRIMARY_KEY", "1", "Id", "ASC", "INT64"},
	},
	"INDEX_OPTIONS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE"},
		{"", "Docs", "ByVector", "distance_type", "STRING", "COSINE"},
		{"", "Docs", "ByVector", "num_leaves", "INT64", "100"},
		{"", "Docs", "ByVector", "system_optimized_num_leaves", "INT64", "100"},
		{"", "Docs", "ByVector", "system_optimized_tree_depth", "INT64", "2"},
	},
	"TABLE_CONSTRAINTS": {
		{"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "CONSTRAINT_SCHEMA", "CONSTRAINT_TYPE", "ENFORCED"},
		{"", "Docs", "ToOther", "", "FOREIGN KEY", "NO"},
	},
	"REFERENTIAL_CONSTRAINTS": {
		{"CONSTRAINT_SCHEMA", "CONSTRAINT_NAME", "UNIQUE_CONSTRAINT_SCHEMA", "UNIQUE_CONSTRAINT_NAME", "DELETE_RULE", "UPDATE_RULE", "MATCH_OPTION"},
		{"", "ToOther", "", "PK_Other", "NO ACTION", "NO ACTION", "SIMPLE"},
	},
	"KEY_COLUMN_USAGE": {
		{"CONSTRAINT_SCHEMA", "CONSTRAINT_NAME", "ORDINAL_POSITION", "TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME", "POSITION_IN_UNIQUE_CONSTRAINT"},
		{"", "PK_Other", "1", "", "Other", "Id", ""},
		{"", "ToOther", "1", "", "Docs", "Owner", "1"},
	},
	"CHANGE_STREAMS": {{"CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", "ALL"}, {"", "Changes", "true"}},
	"ROUTINES": {
		{"SPECIFIC_SCHEMA", "SPECIFIC_NAME", "ROUTINE_NAME", "ROUTINE_BODY", "ROUTINE_DEFINITION", "DATA_TYPE"},
		{"", "ANext", "ANext", "SQL", "ZNext(x) + y", "INT64"},
		{"", "Forced", "Forced", "SQL", "(SELECT COUNT(*) FROM Docs@{FORCE_INDEX=ByOwner})", "INT64"},
		{"", "READ_Changes", "READ_Changes", "EXTERNAL", "", ""},
		{"", "ZNext", "ZNext", "SQL", "x + 1", "INT64"},
		{"s", "Bodies", "Bodies", "SQL", "(SELECT COUNT(*) FROM Names)", "INT64"},
		{"s", "Remote", "Remote", "EXTERNAL", "", "STRING"},
	},
	"PARAMETERS": {
		{"SPECIFIC_SCHEMA", "SPECIFIC_NAME", "ORDINAL_POSITION", "PARAMETER_NAME", "DATA_TYPE", "PARAMETER_DEFAULT"},
		{"", "ANext", "1", "x", "INT64", ""},
		{"", "ANext", "2", "y", "INT64", "2"},
		{"", "ZNext", "1", "x", "INT64", ""},
		{"s", "Remote", "1", "x", "STRING", ""},
	},
	"ROUTINE_OPTIONS": {
		{"SPECIFIC_SCHEMA", "SPECIFIC_NAME", "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE"},
		{"s", "Remote", "endpoint", "STRING", "https://us-central1-p.cloudfunctions.net/f"},
	},
	// The emulator has this one, and states the properties of a label in any order.
	"PROPERTY_GRAPHS": {{"PROPERTY_GRAPH_SCHEMA", "PROPERTY_GRAPH_NAME", "PROPERTY_GRAPH_METADATA_JSON"}, {"", "Library", `{
		"name": "Library",
		"labels": [{"name": "Doc", "propertyDeclarationNames": ["Text", "Id"]}],
		"nodeTables": [{
			"name": "Docs", "kind": "NODE", "baseSchemaName": "", "baseTableName": "Docs", "keyColumns": ["Id"], "labelNames": ["Doc"],
			"propertyDefinitions": [{"propertyDeclarationName": "Id", "valueExpressionSql": "Id"}, {"propertyDeclarationName": "Text", "valueExpressionSql": "Body"}]
		}]
	}`}},
	"ROLES":         {{"ROLE_NAME", "IS_SYSTEM"}, {"public", "true"}, {"reader", "false"}, {"writer", "false"}},
	"ROLE_GRANTEES": {{"ROLE_NAME", "GRANTEE"}, {"reader", "writer"}},
	"TABLE_PRIVILEGES": {
		{"TABLE_SCHEMA", "TABLE_NAME", "GRANTEE", "PRIVILEGE_TYPE"},
		{"", "Docs", "writer", "DELETE"}, {"", "Names", "reader", "SELECT"},
	},
	"COLUMN_PRIVILEGES": {
		{"TABLE_SCHEMA", "TABLE_NAME", "GRANTEE", "PRIVILEGE_TYPE", "COLUMN_NAME"},
		{"", "Docs", "writer", "UPDATE", "At"}, {"", "Docs", "writer", "UPDATE", "Body"},
	},
	"CHANGE_STREAM_PRIVILEGES": {{"CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", "GRANTEE", "PRIVILEGE_TYPE"}, {"", "Changes", "reader", "SELECT"}},
	"ROUTINE_PRIVILEGES":       {{"SPECIFIC_SCHEMA", "SPECIFIC_NAME", "GRANTEE", "PRIVILEGE_TYPE"}, {"", "READ_Changes", "reader", "EXECUTE"}},
}

// tableReader answers the queries of a sync from rows.
type tableReader struct {
	tables map[string][][]string
	// fails is a table whose read fails.
	fails string
}

func (tableReader) Close() {}

var (
	fromTable = regexp.MustCompile(`FROM INFORMATION_SCHEMA\.(\w+)`)
	// selected is one column of a read, and an empty one is not on the server.
	selected = regexp.MustCompile("IFNULL\\(\\w+\\(`(\\w+)`[^)]*\\), ''\\)|''")
)

func (r tableReader) Query(_ context.Context, statement string) (RowIterator, error) {
	table := fromTable.FindStringSubmatch(statement)[1]
	if table == r.fails {
		return nil, errors.New("not now")
	}
	var rows [][]string
	if strings.HasPrefix(statement, "SELECT TABLE_NAME, COLUMN_NAME, SPANNER_TYPE") {
		for name, table := range r.tables {
			for _, column := range table[0] {
				rows = append(rows, []string{name, column, "STRING(MAX)"})
			}
		}
	} else {
		columns, _, _ := strings.Cut(statement, " FROM ")
		at := make(map[string]int)
		for i, column := range r.tables[table][0] {
			at[column] = i
		}
		for _, from := range r.tables[table][1:] {
			var row []string
			for _, column := range selected.FindAllStringSubmatch(columns, -1) {
				if column[1] == "" {
					row = append(row, "")
				} else {
					row = append(row, from[at[column[1]]])
				}
			}
			rows = append(rows, row)
		}
	}
	iter := &tapeRowIterator{}
	for _, row := range rows {
		cells := make([]Cell, 0, len(row))
		for _, value := range row {
			cells = append(cells, Cell{Value: structpb.NewStringValue(value)})
		}
		iter.rows = append(iter.rows, cells)
	}
	return iter, nil
}

// TestDumpDocumented syncs what the emulator's INFORMATION_SCHEMA cannot state
// from rows as the reference documents them, and creates the dump on the
// emulator, which takes the DDL of all of it.
func TestDumpDocumented(t *testing.T) {
	ctx := context.Background()
	metadata, err := syncDatabase(ctx, tableReader{tables: documented}, "documented")
	require.NoError(t, err)
	dumped := dumpOf(t, metadata)
	dumpGolden(t, dumped, filepath.Join("testdata", "dump", "documented.sql"))

	testcontainer.Create(t, "documented", "documented", nil, nil)
	d := openDriver(t, "documented", "documented")
	defer d.Close()
	// The emulator does not take a grant on columns.
	columnGrant := "GRANT UPDATE(`At`, Body) ON TABLE Docs TO ROLE writer;\n"
	require.Contains(t, dumped, columnGrant)
	_, err = d.Execute(ctx, strings.Replace(dumped, columnGrant, "", 1), driver.ExecuteOptions{})
	require.NoError(t, err)
}

// TestSyncReadFails fails a sync that cannot read one of the tables.
func TestSyncReadFails(t *testing.T) {
	for table := range documented {
		_, err := syncDatabase(context.Background(), tableReader{tables: documented, fails: table}, "db")
		require.ErrorContains(t, err, "not now", table)
	}
	_, err := syncDatabase(context.Background(), tableReader{tables: map[string][][]string{"VIEWS": {{"TABLE_SCHEMA"}}, "COLUMNS": {{"TABLE_SCHEMA"}}}}, "db")
	require.EqualError(t, err, "INFORMATION_SCHEMA.COLUMNS does not describe INFORMATION_SCHEMA")
}
