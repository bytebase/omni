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
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "UTF8", Collation: "en_US.UTF-8", Owner: "alice"}, "CREATE DATABASE \"db\" ENCODING \"UTF8\" LC_COLLATE \"en_US.UTF-8\";\nALTER DATABASE \"db\" OWNER TO \"alice\";"},
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "UTF8", Owner: "alice"}, "CREATE DATABASE \"db\" ENCODING \"UTF8\";\nALTER DATABASE \"db\" OWNER TO \"alice\";"},
		{analysis.CreateDatabaseRequest{Name: "a\"b", Owner: "o\"w", Collation: "c\"\\"}, "CREATE DATABASE \"a\"b\" ENCODING \"\" LC_COLLATE \"c\\\"\\\\\";\nALTER DATABASE \"a\"b\" OWNER TO \"o\"w\";"},
	}
	for _, tt := range tests {
		if got := Engine.CreateDatabase(tt.request); got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, want %q", tt.request, got, tt.want)
		}
	}
}

func TestCheckCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{Owner: "o"}, ""},
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "C"}, "database owner is required for CockroachDB"},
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
