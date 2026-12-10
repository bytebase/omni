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
		{analysis.CreateDatabaseRequest{Name: "db", Owner: "alice", ConnectedUser: "admin"}, "CREATE DATABASE \"db\" WITH\n\tOWNER=\"alice\";"},
		{analysis.CreateDatabaseRequest{Name: "db", Owner: "admin", ConnectedUser: "admin"}, "CREATE DATABASE \"db\";"},
		{analysis.CreateDatabaseRequest{Name: "db", Owner: "alice"}, "CREATE DATABASE \"db\";"},
		{analysis.CreateDatabaseRequest{Name: "a\"b", Owner: "o\"w", ConnectedUser: "admin"}, "CREATE DATABASE \"a\"\"b\" WITH\n\tOWNER=\"o\"\"w\";"},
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
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "C"}, "database owner is required for Redshift"},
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
