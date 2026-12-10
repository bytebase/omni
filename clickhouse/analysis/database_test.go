package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
)

func TestCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		want    string
	}{
		{analysis.CreateDatabaseRequest{Name: "db"}, "CREATE DATABASE `db`;"},
		{analysis.CreateDatabaseRequest{Name: "db", Cluster: "c1"}, "CREATE DATABASE `db` ON CLUSTER `c1`;"},
		{analysis.CreateDatabaseRequest{Name: "a`b", Cluster: "c`1"}, "CREATE DATABASE `a\\`b` ON CLUSTER `c\\`1`;"},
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
		{analysis.CreateDatabaseRequest{Owner: "o"}, ""},
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "c"}, "ClickHouse does not support character set, but got UTF8"},
		{analysis.CreateDatabaseRequest{Collation: "c"}, "ClickHouse does not support collation, but got c"},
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
	db := testcontainer.Open(t)
	_, script, err := Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: createdName})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(script); err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	var count uint64
	if err := db.QueryRow("SELECT count() FROM system.databases WHERE name = ?", createdName).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("found %d databases named %s", count, createdName)
	}
}
