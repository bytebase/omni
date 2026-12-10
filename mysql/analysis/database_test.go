package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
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
		if _, got, err := Engine.CreateDatabase(tt.request); err != nil || got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, %v, want %q", tt.request, got, err, tt.want)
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
		if database, script, err := Engine.CreateDatabase(tt.request); err != nil || database != tt.want || script != tt.script {
			t.Errorf("CreateDatabase(%+v) = %q, %q, %v, want %q, %q", tt.request, database, script, err, tt.want, tt.script)
		}
	}
}

func TestCreateDatabaseRefuses(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"}, ""},
		{analysis.CreateDatabaseRequest{Collation: "utf8mb4_bin"}, "character set missing for MYSQL"},
		{analysis.CreateDatabaseRequest{CharacterSet: "utf8mb4"}, "collation missing for MYSQL"},
		{analysis.CreateDatabaseRequest{}, "character set missing for MYSQL"},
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

// createdName holds every character the scripts escape.
const createdName = "cre\"at`ed\\"

// TestCreateDatabaseOnEngine runs the script on the pinned server and reads
// back the database it created.
func TestCreateDatabaseOnEngine(t *testing.T) {
	db := testcontainer.OpenEmpty(t)
	_, script, err := Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: createdName, CharacterSet: "latin1", Collation: "latin1_bin"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(script); err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	var charset, collation string
	if err := db.QueryRow("SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", createdName).Scan(&charset, &collation); err != nil {
		t.Fatal(err)
	}
	if charset != "latin1" || collation != "latin1_bin" {
		t.Errorf("created database has character set %q, collation %q", charset, collation)
	}
}
