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
		if _, got := Engine.CreateDatabase(tt.request); got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, want %q", tt.request, got, tt.want)
		}
	}
}

func TestCreateDatabaseName(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		want    string
		script  string
	}{
		{analysis.CreateDatabaseRequest{Name: "MyDb", CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, "MyDb", "CREATE DATABASE `MyDb` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;"},
		{analysis.CreateDatabaseRequest{Name: "MyDb", CharacterSet: "utf8mb4", Collation: "utf8mb4_bin", LowerCaseTableNames: 1}, "mydb", "CREATE DATABASE `mydb` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;"},
		{analysis.CreateDatabaseRequest{Name: "MyDb", CharacterSet: "utf8mb4", Collation: "utf8mb4_bin", LowerCaseTableNames: 2}, "mydb", "CREATE DATABASE `mydb` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;"},
	}
	for _, tt := range tests {
		if database, script := Engine.CreateDatabase(tt.request); database != tt.want || script != tt.script {
			t.Errorf("CreateDatabase(%+v) = %q, %q, want %q, %q", tt.request, database, script, tt.want, tt.script)
		}
	}
}

func TestCheckCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, ""},
		{analysis.CreateDatabaseRequest{Collation: "utf8mb4_bin"}, "character set missing for OCEANBASE"},
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4"}, "collation missing for OCEANBASE"},
		{analysis.CreateDatabaseRequest{}, "character set missing for OCEANBASE"},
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
