package parser

import "testing"

func TestLexerLineCommentEndsAtCarriageReturn(t *testing.T) {
	for _, sql := range []string{"SELECT 1 -- c\r+ 1", "SELECT 1 # c\r+ 1"} {
		tokens := Tokenize(sql)
		if len(tokens) != 4 || tokens[2].Type != '+' {
			t.Errorf("Tokenize(%q) = %+v, want SELECT 1 + 1", sql, tokens)
		}
	}
}
