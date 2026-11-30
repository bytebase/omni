package analysis

import (
	"bytes"
	"database/sql"
	"testing"

	"github.com/bytebase/omni/mariadb/internal/testcontainer"
)

func TestLiteralWriter(t *testing.T) {
	if got := Engine.QuoteIdentifier("a`b"); got != "`a``b`" {
		t.Errorf("QuoteIdentifier = %s", got)
	}
	got, err := Engine.StringLiteral("it's\\\x00\n\r\x1a\t")
	if want := `'it''s\\\0\n\r\Z` + "\t'"; err != nil || got != want {
		t.Errorf("StringLiteral = %s, %v, want %s", got, err, want)
	}
	if got := Engine.BytesLiteral([]byte{0x00, 0xff}); got != "X'00ff'" {
		t.Errorf("BytesLiteral = %s", got)
	}
	if got := Engine.BytesLiteral(nil); got != "X''" {
		t.Errorf("BytesLiteral(nil) = %s", got)
	}
}

// TestLiteralWriterOnEngine reads each literal back from the pinned server.
func TestLiteralWriterOnEngine(t *testing.T) {
	db := testcontainer.OpenEmpty(t)
	name := "a`b'c\"d\\"
	for _, value := range []string{"it's \"q\"", `back\slash \n \0 \x41 \Z`, "line\nbreak\r\nend\r", "a\\\nb", "a\\\r\nb", "trailing\\", "é😀​", "a\x00b\x1a"} {
		literal, err := Engine.StringLiteral(value)
		if err != nil {
			t.Fatal(err)
		}
		readLiteral(t, db, "SELECT "+literal+" AS "+Engine.QuoteIdentifier(name), name, []byte(value))
	}
	for _, value := range [][]byte{{0x00, 0x27, 0x5c, 0xff, 0x0a}, {}} {
		readLiteral(t, db, "SELECT "+Engine.BytesLiteral(value)+" AS "+Engine.QuoteIdentifier(name), name, value)
	}
}

func readLiteral(t *testing.T, db *sql.DB, query, column string, want []byte) {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if !rows.Next() {
		t.Fatalf("%s: no row: %v", query, rows.Err())
	}
	var got []byte
	if err := rows.Scan(&got); err != nil {
		t.Fatal(err)
	}
	if columns[0] != column || !bytes.Equal(got, want) {
		t.Errorf("%s read back column %q value %q", query, columns[0], got)
	}
}
