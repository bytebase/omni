package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/parser"
)

// statementShape is text's analysis.StatementShape under OceanBase's lexer, or text
// itself when it does not lex. A double-quoted string keeps its text, because
// ANSI_QUOTES makes it an identifier.
func statementShape(text string) string {
	lexer := parser.NewLexer(text)
	var tokens []analysis.ShapeToken
	for token := lexer.NextToken(); token.Type != 0 && !lexer.Failed(); token = lexer.NextToken() {
		literal := parser.IsLiteralTokenType(token.Type) && text[token.Loc] != '"'
		tokens = append(tokens, analysis.ShapeToken{Start: token.Loc, End: token.End, Literal: literal})
	}
	if lexer.Failed() {
		return text
	}
	return analysis.StatementShape(text, tokens)
}
