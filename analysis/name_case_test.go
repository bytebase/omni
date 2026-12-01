package analysis

import (
	"testing"

	"github.com/bytebase/omni/metadata"
)

func TestObjectNamesCaseSensitive(t *testing.T) {
	// Each engine's answer for lower_case_table_names 0, 1 and 2.
	want := map[string][3]bool{
		"MYSQL":     {true, false, false},
		"MARIADB":   {true, false, false},
		"OCEANBASE": {true, false, false},
		"DORIS":     {true, false, false},
		"TIDB":      {false, false, false},
		"SPANNER":   {false, false, false},
		"MSSQL":     {false, false, false},
		"STARROCKS": {true, true, true},
		"BIGQUERY":  {true, true, true},
		"POSTGRES":  {true, true, true},
		"ORACLE":    {true, true, true},
		"":          {true, true, true},
	}
	for engine, answers := range want {
		for lowerCaseTableNames, answer := range answers {
			if got := ObjectNamesCaseSensitive(engine, int32(lowerCaseTableNames)); got != answer {
				t.Errorf("ObjectNamesCaseSensitive(%q, %d) = %v, want %v", engine, lowerCaseTableNames, got, answer)
			}
		}
	}
}

func TestDatabaseNameCase(t *testing.T) {
	sensitive := &metadata.DatabaseSchemaMetadata{CaseSensitiveNames: true}
	insensitive := &metadata.DatabaseSchemaMetadata{}
	tests := []struct {
		engine        string
		serverObjects bool
		database      *metadata.DatabaseSchemaMetadata
		objects       bool
		details       bool
	}{
		{"MSSQL", false, sensitive, true, true},
		{"MSSQL", true, insensitive, false, false},
		{"MSSQL", true, nil, false, false},
		{"MYSQL", true, sensitive, true, false},
		{"MYSQL", false, insensitive, false, false},
		{"MARIADB", true, nil, true, false},
		{"TIDB", false, nil, false, false},
		{"OCEANBASE", true, nil, true, false},
		{"DORIS", true, nil, true, false},
		{"STARROCKS", true, nil, true, false},
		{"SPANNER", false, nil, false, false},
		{"BIGQUERY", true, nil, true, false},
		{"POSTGRES", true, sensitive, true, true},
		{"POSTGRES", false, insensitive, false, true},
		{"ORACLE", true, nil, true, true},
		{"SNOWFLAKE", true, nil, true, true},
	}
	for _, tc := range tests {
		objects, details := DatabaseNameCase(tc.engine, tc.serverObjects, tc.database)
		if objects != tc.objects || details != tc.details {
			t.Errorf("DatabaseNameCase(%q, %v, %v) = %v, %v, want %v, %v", tc.engine, tc.serverObjects, tc.database, objects, details, tc.objects, tc.details)
		}
	}
}
