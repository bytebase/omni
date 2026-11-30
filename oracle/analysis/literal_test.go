package analysis

import (
	"bytes"
	"database/sql"
	"strings"
	"testing"

	"github.com/bytebase/omni/oracle/internal/testcontainer"
)

func TestLiteralWriter(t *testing.T) {
	if got := Engine.QuoteIdentifier("a b"); got != `"a b"` {
		t.Errorf("QuoteIdentifier = %s", got)
	}
	if got, err := Engine.StringLiteral("it's \\n\n"); err != nil || got != "'it''s \\n\n'" {
		t.Errorf("StringLiteral = %q, %v", got, err)
	}
	long := strings.Repeat("a", 1999) + "é" + strings.Repeat("'", 2001)
	want := "TO_CLOB('" + strings.Repeat("a", 1999) + "') || TO_CLOB('é" + strings.Repeat("''", 1998) + "') || TO_CLOB('" + strings.Repeat("''", 3) + "')"
	if got, err := Engine.StringLiteral(long); err != nil || got != want {
		t.Errorf("StringLiteral(long) = %q, %v", got, err)
	}
	if got := Engine.BytesLiteral([]byte{0x00, 0xff}); got != "HEXTORAW('00ff')" {
		t.Errorf("BytesLiteral = %s", got)
	}
}

// TestLiteralWriterOnEngine reads each literal back from the pinned server.
func TestLiteralWriterOnEngine(t *testing.T) {
	db := testcontainer.Open(t, "SYSTEM")
	name := "a b'c"
	for _, value := range []string{"it's \"q\"", `back\slash \n \0 \x41 \Z`, "line\nbreak\r\nend\r", "a\\\nb", "a\\\r\nb", "trailing\\", "é😀​", "a\x00b", strings.Repeat("é'x", 1500)} {
		literal, err := Engine.StringLiteral(value)
		if err != nil {
			t.Fatal(err)
		}
		readLiteral(t, db, "SELECT "+literal+" AS "+Engine.QuoteIdentifier(name)+" FROM dual", name, []byte(value))
	}
	for _, value := range [][]byte{{0x00, 0x27, 0x5c, 0xff, 0x0a}} {
		readLiteral(t, db, "SELECT "+Engine.BytesLiteral(value)+" AS "+Engine.QuoteIdentifier(name)+" FROM dual", name, value)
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
