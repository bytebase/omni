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
		{analysis.CreateDatabaseRequest{Name: "db", Collection: "users"}, "db.createCollection(\"users\");"},
		{analysis.CreateDatabaseRequest{Name: "db", Collection: "a\"b"}, "db.createCollection(\"a\\\"b\");"},
		{analysis.CreateDatabaseRequest{Collection: "a\\b\r\n"}, "db.createCollection(\"a\\\\b\\r\\n\");"},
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
		{analysis.CreateDatabaseRequest{Collection: "users"}, ""},
		{analysis.CreateDatabaseRequest{Collection: "users", CharacterSet: "x", Collation: "y", Owner: "z"}, ""},
		{analysis.CreateDatabaseRequest{Name: "db"}, "collection name is required for MongoDB"},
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
