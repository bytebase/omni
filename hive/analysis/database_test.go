package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		want    string
	}{
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "x", Collation: "y"}, "CREATE DATABASE db;"},
		{analysis.CreateDatabaseRequest{Name: "my db", CharacterSet: "x", Collation: "y"}, "CREATE DATABASE my db;"},
	}
	for _, tt := range tests {
		if _, got, err := Engine.CreateDatabase(tt.request); err != nil || got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, %v, want %q", tt.request, got, err, tt.want)
		}
	}
}

func TestCreateDatabaseRefuses(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, ""},
		{analysis.CreateDatabaseRequest{Collation: "utf8mb4_bin"}, "character set missing for HIVE"},
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4"}, "collation missing for HIVE"},
		{analysis.CreateDatabaseRequest{}, "character set missing for HIVE"},
	}
	for _, tt := range tests {
		_, _, err := Engine.CreateDatabase(tt.request)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tt.wantErr {
			t.Errorf("CreateDatabase(%+v) err = %q, want %q", tt.request, got, tt.wantErr)
		}
	}
}
