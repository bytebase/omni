package analysis

import "testing"

func TestLiteralWriter(t *testing.T) {
	if got := Engine.QuoteIdentifier("a`b\\"); got != "`a\\`b\\\\`" {
		t.Errorf("QuoteIdentifier = %s", got)
	}
	if got, err := Engine.StringLiteral("it's \\\x00\r\n\""); err != nil || got != `'it\'s \\\x00\r\n"'` {
		t.Errorf("StringLiteral = %s, %v", got, err)
	}
	if got := Engine.BytesLiteral([]byte{0x00, 0xff}); got != `B'\x00\xff'` {
		t.Errorf("BytesLiteral = %s", got)
	}
}
