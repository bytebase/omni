package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/parser"
)

// statementShape is text's analysis.StatementShape under Redshift's lexer, or text
// itself when it does not lex.
func statementShape(text string) string {
	lexer := parser.NewLexer(text)
	var tokens []analysis.ShapeToken
	for token := lexer.NextToken(); token.Type != 0 && lexer.Err == nil; token = lexer.NextToken() {
		tokens = append(tokens, analysis.ShapeToken{Start: token.Loc, End: token.End, Literal: parser.IsLiteralTokenType(parser.MapTokenType(token.Type))})
	}
	if lexer.Err != nil {
		return text
	}
	return analysis.StatementShape(text, tokens)
}
