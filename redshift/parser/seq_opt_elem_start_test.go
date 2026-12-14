package parser

import (
	"testing"
)

// TestIsNumericOnlyStartMatchesSlice checks isNumericOnlyStart against every
// keyword, none of which starts a NumericOnly, and the tokens that do.
func TestIsNumericOnlyStartMatchesSlice(t *testing.T) {
	for _, kw := range Keywords {
		p := &Parser{cur: Token{Type: kw.Token, Str: kw.Name}}
		if p.isNumericOnlyStart() {
			t.Errorf("isNumericOnlyStart(%q) = true", kw.Name)
		}
	}
	for sql, want := range map[string]bool{"1": true, "1.5": true, "+1": true, "-1.5": true, "'1'": false, "x": false, "(": false} {
		p := &Parser{lexer: NewLexer(sql)}
		p.advance()
		if got := p.isNumericOnlyStart(); got != want {
			t.Errorf("isNumericOnlyStart(%q) = %v, want %v", sql, got, want)
		}
	}
}
