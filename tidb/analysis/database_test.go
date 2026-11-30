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
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "utf8mb4", Collation: "utf8mb4_general_ci"}, "CREATE DATABASE `db` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;"},
		{analysis.CreateDatabaseRequest{Name: "a`b", CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, "CREATE DATABASE `a``b` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;"},
	}
	for _, tt := range tests {
		if got := Engine.CreateDatabase(tt.request); got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, want %q", tt.request, got, tt.want)
		}
	}
}

func TestCreatedDatabaseName(t *testing.T) {
	request := analysis.CreateDatabaseRequest{Name: "MyDb", LowerCaseTableNames: 2}
	if got := analysis.CreatedDatabaseName(Engine, request); got != "MyDb" {
		t.Errorf("CreatedDatabaseName(%+v) = %q, want %q", request, got, "MyDb")
	}
}

func TestCheckCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, ""},
		{analysis.CreateDatabaseRequest{Collation: "utf8mb4_bin"}, "character set missing for TIDB"},
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4"}, "collation missing for TIDB"},
		{analysis.CreateDatabaseRequest{}, "character set missing for TIDB"},
	}
	for _, tt := range tests {
		err := Engine.CheckCreateDatabase(tt.request)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tt.wantErr {
			t.Errorf("CheckCreateDatabase(%+v) = %q, want %q", tt.request, got, tt.wantErr)
		}
	}
}
