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
		{analysis.CreateDatabaseRequest{Name: "DB"}, "CREATE DATABASE DB;"},
		{analysis.CreateDatabaseRequest{Name: "my db"}, "CREATE DATABASE MY DB;"},
	}
	for _, tt := range tests {
		if _, got, err := Engine.CreateDatabase(tt.request); err != nil || got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, %v, want %q", tt.request, got, err, tt.want)
		}
	}
}

func TestCreateDatabaseName(t *testing.T) {
	request := analysis.CreateDatabaseRequest{Name: "MyDb"}
	if got, _, err := Engine.CreateDatabase(request); err != nil || got != "MYDB" {
		t.Errorf("CreateDatabase(%+v) database = %q, %v, want %q", request, got, err, "MYDB")
	}
}

func TestCreateDatabaseRefuses(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{Owner: "o"}, ""},
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "c"}, "Snowflake does not support character set, but got UTF8"},
		{analysis.CreateDatabaseRequest{Collation: "c"}, "Snowflake does not support collation, but got c"},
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
