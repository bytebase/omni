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
		{analysis.CreateDatabaseRequest{Name: "db"}, "CREATE DATABASE `db`;"},
		{analysis.CreateDatabaseRequest{Name: "db", Cluster: "c1"}, "CREATE DATABASE `db` ON CLUSTER `c1`;"},
		{analysis.CreateDatabaseRequest{Name: "a`b", Cluster: "c`1"}, "CREATE DATABASE `a`b` ON CLUSTER `c`1`;"},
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
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "c"}, "ClickHouse does not support character set, but got UTF8"},
		{analysis.CreateDatabaseRequest{Collation: "c"}, "ClickHouse does not support collation, but got c"},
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
