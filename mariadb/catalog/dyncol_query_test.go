package catalog

import (
	"strings"
	"testing"
)

// TestDynColCharTakesTheConnectionCharset checks that a dynamic column's CHAR
// value type with no character set is stored with the connection's, as
// mariadb:11.8.8 stores it after SET NAMES latin1 COLLATE latin1_bin:
// char charset latin1 collate latin1_bin, and a COLLATE written alone keeps
// its own character set.
func TestDynColCharTakesTheConnectionCharset(t *testing.T) {
	c := New()
	results, err := c.Exec("CREATE DATABASE d; USE d; SET NAMES latin1 COLLATE latin1_bin; "+
		"CREATE VIEW v AS SELECT COLUMN_CREATE('a', 'x' AS CHAR, 'b', 'y' AS CHAR BINARY, 'c', 'z' AS CHAR COLLATE utf8mb4_bin, 'd', 'w' AS NCHAR) AS c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatal(r.Error)
		}
	}
	want := "column_create('a','x' AS char charset latin1 collate latin1_bin ,'b','y' AS char charset latin1 collate latin1_bin ," +
		"'c','z' AS char charset utf8mb4 collate utf8mb4_bin ,'d','w' AS char charset utf8mb3 collate utf8mb3_general_ci )"
	if got := c.ShowCreateView("d", "v"); !strings.Contains(got, want) {
		t.Errorf("ShowCreateView:\n got: %s\nwant it to hold: %s", got, want)
	}
}
