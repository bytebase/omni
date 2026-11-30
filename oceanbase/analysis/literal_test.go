package analysis

import "testing"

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
