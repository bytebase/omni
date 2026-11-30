package analysis

import "testing"

func TestLiteralWriter(t *testing.T) {
	if got := Engine.QuoteIdentifier(`a"b`); got != `"a""b"` {
		t.Errorf("QuoteIdentifier = %s", got)
	}
	if got, err := Engine.StringLiteral(`it's \n`); err != nil || got != `'it''s \\n'` {
		t.Errorf("StringLiteral = %s, %v", got, err)
	}
	if _, err := Engine.StringLiteral("a\x00b"); err == nil {
		t.Error("StringLiteral accepted NUL")
	}
	if got := Engine.BytesLiteral([]byte{0x00, 0xff}); got != "from_hex('00ff')" {
		t.Errorf("BytesLiteral = %s", got)
	}
}
