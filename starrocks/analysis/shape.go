package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/parser"
)

// statementShape is text's analysis.StatementShape under StarRocks's lexer, or text
// itself when it does not lex. The literals of a /*+ ... */ hint keep their text.
func statementShape(text string) string {
	tokens, errs := parser.Tokenize(text)
	if len(errs) > 0 {
		return text
	}
	shapeTokens := make([]analysis.ShapeToken, 0, len(tokens))
	inHint := false
	for _, token := range tokens[:len(tokens)-1] {
		switch text[token.Loc.Start:token.Loc.End] {
		case "/*+":
			inHint = true
		case "*/":
			inHint = false
		}
		literal := parser.IsLiteralTokenType(token.Kind) && !inHint
		shapeTokens = append(shapeTokens, analysis.ShapeToken{Start: token.Loc.Start, End: token.Loc.End, Literal: literal})
	}
	return analysis.StatementShape(text, shapeTokens)
}
