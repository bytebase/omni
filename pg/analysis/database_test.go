package analysis

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

func TestCreateDatabase(t *testing.T) {
	tests := []struct {
		request analysis.CreateDatabaseRequest
		want    string
	}{
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "UTF8", Collation: "en_US.UTF-8", Owner: "alice"}, "CREATE DATABASE \"db\" ENCODING \"UTF8\" LC_COLLATE \"en_US.UTF-8\";\nALTER DATABASE \"db\" OWNER TO \"alice\";"},
		{analysis.CreateDatabaseRequest{Name: "db", CharacterSet: "UTF8", Owner: "alice"}, "CREATE DATABASE \"db\" ENCODING \"UTF8\";\nALTER DATABASE \"db\" OWNER TO \"alice\";"},
		{analysis.CreateDatabaseRequest{Name: "a\"b", Owner: "o\"w", Collation: "c\"\\"}, "CREATE DATABASE \"a\"\"b\" ENCODING \"\" LC_COLLATE \"c\"\"\\\";\nALTER DATABASE \"a\"\"b\" OWNER TO \"o\"\"w\";"},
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
		{analysis.CreateDatabaseRequest{CharacterSet: "UTF8", Collation: "C"}, "database owner is required for PostgreSQL"},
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
	if _, err := db.Exec(`CREATE ROLE "created""owner"`); err != nil {
		t.Fatal(err)
	}
	// A collation other than the template's needs TEMPLATE template0.
	var collation string
	if err := db.QueryRow("SELECT datcollate FROM pg_database WHERE datname = 'template1'").Scan(&collation); err != nil {
		t.Fatal(err)
	}
	_, script, err := Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: createdName, CharacterSet: "UTF8", Collation: collation, Owner: `created"owner`})
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range strings.Split(script, "\n") {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	var encoding, gotCollation, owner string
	if err := db.QueryRow("SELECT pg_encoding_to_char(encoding), datcollate, pg_get_userbyid(datdba) FROM pg_database WHERE datname = $1", createdName).Scan(&encoding, &gotCollation, &owner); err != nil {
		t.Fatal(err)
	}
	if encoding != "UTF8" || gotCollation != collation || owner != `created"owner` {
		t.Errorf("created database has encoding %q, collation %q, owner %q", encoding, gotCollation, owner)
	}
}
