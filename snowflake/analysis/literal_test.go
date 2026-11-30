package analysis

import "testing"

func TestLiteralWriter(t *testing.T) {
	if got := Engine.QuoteIdentifier(`a"b`); got != `"a""b"` {
		t.Errorf("QuoteIdentifier = %s", got)
	}
	if got, err := Engine.StringLiteral("it's \\n\x0012"); err != nil || got != `'it''s \\n\x0012'` {
		t.Errorf("StringLiteral = %s, %v", got, err)
	}
	if got := Engine.BytesLiteral([]byte{0x00, 0xff}); got != "TO_BINARY('00ff', 'HEX')" {
		t.Errorf("BytesLiteral = %s", got)
	}
}
