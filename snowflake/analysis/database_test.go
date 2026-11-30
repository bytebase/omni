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
		if got := Engine.CreateDatabase(tt.request); got != tt.want {
			t.Errorf("CreateDatabase(%+v) = %q, want %q", tt.request, got, tt.want)
		}
	}
}

func TestCreatedDatabaseName(t *testing.T) {
	request := analysis.CreateDatabaseRequest{Name: "MyDb"}
	if got := analysis.CreatedDatabaseName(Engine, request); got != "MYDB" {
		t.Errorf("CreatedDatabaseName(%+v) = %q, want %q", request, got, "MYDB")
	}
}

func TestCheckCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		wantErr string
	}{
		{analysis.CreateDatabaseRequest{Owner: "o"}, ""},
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "c"}, "Snowflake does not support character set, but got UTF8"},
		{analysis.CreateDatabaseRequest{Collation: "c"}, "Snowflake does not support collation, but got c"},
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
