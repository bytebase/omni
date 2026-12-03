package analysis

import (
	"testing"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
)

func TestObjectNamesCaseSensitive(t *testing.T) {
	// Each engine's answer for lower_case_table_names 0, 1 and 2.
	want := map[engine.Kind][3]bool{
		engine.MySQL:     {true, false, false},
		engine.MariaDB:   {true, false, false},
		engine.OceanBase: {true, false, false},
		engine.Doris:     {true, false, false},
		engine.TiDB:      {false, false, false},
		engine.Spanner:   {false, false, false},
		engine.MSSQL:     {false, false, false},
		engine.StarRocks: {true, true, true},
		engine.BigQuery:  {true, true, true},
		engine.Postgres:  {true, true, true},
		engine.Oracle:    {true, true, true},
		0:                {true, true, true},
	}
	for kind, answers := range want {
		for lowerCaseTableNames, answer := range answers {
			if got := ObjectNamesCaseSensitive(kind, int32(lowerCaseTableNames)); got != answer {
				t.Errorf("ObjectNamesCaseSensitive(%v, %d) = %v, want %v", kind, lowerCaseTableNames, got, answer)
			}
		}
	}
}

func TestDatabaseNameCase(t *testing.T) {
	sensitive := &metadata.DatabaseSchemaMetadata{CaseSensitiveNames: true}
	insensitive := &metadata.DatabaseSchemaMetadata{}
	tests := []struct {
		kind          engine.Kind
		serverObjects bool
		database      *metadata.DatabaseSchemaMetadata
		objects       bool
		details       bool
	}{
		{engine.MSSQL, false, sensitive, true, true},
		{engine.MSSQL, true, insensitive, false, false},
		{engine.MSSQL, true, nil, false, false},
		{engine.MySQL, true, sensitive, true, false},
		{engine.MySQL, false, insensitive, false, false},
		{engine.MariaDB, true, nil, true, false},
		{engine.TiDB, false, nil, false, false},
		{engine.OceanBase, true, nil, true, false},
		{engine.Doris, true, nil, true, false},
		{engine.StarRocks, true, nil, true, false},
		{engine.Spanner, false, nil, false, false},
		{engine.BigQuery, true, nil, true, false},
		{engine.Postgres, true, sensitive, true, true},
		{engine.Postgres, false, insensitive, false, true},
		{engine.Oracle, true, nil, true, true},
		{engine.Snowflake, true, nil, true, true},
	}
	for _, tc := range tests {
		objects, details := DatabaseNameCase(tc.kind, tc.serverObjects, tc.database)
		if objects != tc.objects || details != tc.details {
			t.Errorf("DatabaseNameCase(%v, %v, %v) = %v, %v, want %v, %v", tc.kind, tc.serverObjects, tc.database, objects, details, tc.objects, tc.details)
		}
	}
}
