package parser

import "testing"

// TestStringEscapes holds the backslash escapes of a plain string, and that Split
// ends each string where the lexer does.
func TestStringEscapes(t *testing.T) {
	for _, tc := range []struct{ literal, want string }{
		{`'it\'s; x'`, `it's; x`},
		{`'it''s \\'`, `it's \`},
		{`'\\\''`, `\'`},
		{`'a\nb\tc\101'`, "a\nb\tcA"},
		{`'C:\users \x \d+'`, `C:users x d+`},
	} {
		tok := NewLexer(tc.literal).NextToken()
		if tok.Type != lex_SCONST || tok.Str != tc.want || tok.End != len(tc.literal) {
			t.Errorf("%s lexes as %+v, want %q", tc.literal, tok, tc.want)
		}
		if segments := Split("SELECT " + tc.literal + "; SELECT 2"); len(segments) != 2 || segments[1].Text != " SELECT 2" {
			t.Errorf("Split after %s = %+v", tc.literal, segments)
		}
		if _, err := Parse("SELECT " + tc.literal); err != nil {
			t.Errorf("Parse(SELECT %s): %v", tc.literal, err)
		}
	}
	// From AWS's COPY pages.
	for _, option := range []string{`NULL AS '\0'`, `NULL AS '\000'`, `DELIMITER '\302\246\303\254'`} {
		if _, err := Parse("COPY t FROM 's3://b/k' IAM_ROLE default " + option); err != nil {
			t.Errorf("COPY with %s: %v", option, err)
		}
	}
	// A backslash escapes no quote of these, so the first semicolon ends the statement.
	for _, literal := range []string{`U&'\' UESCAPE '!'`, `u&'\' UESCAPE '!'`, `B'\'`, `x'\'`, "U&'a' -- c\n '\\' UESCAPE '!'"} {
		if segments := Split("SELECT " + literal + "; SELECT 2"); len(segments) != 2 {
			t.Errorf("Split after %s = %+v", literal, segments)
		}
	}
	// This is the operator & between a name and a plain string.
	if segments := Split(`SELECT au&'\'; x'; SELECT 2`); len(segments) != 2 {
		t.Errorf("Split after au&'...' = %+v", segments)
	}
	// The backslash takes the quote, so the string has no end.
	if _, err := Parse(`SELECT 'abc\'`); err == nil {
		t.Error("an unterminated string parses")
	}
}
