package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/databricks/parser"
)

// Diagnose reports the first syntax error of each statement, marking the token
// the parser stopped at. A statement that ends too early is marked at its last
// token, and one holding a string, name or comment that never closes where that
// starts.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	positions := analysis.NewPositions(script)
	diagnostics := []analysis.Diagnostic{}
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		_, err := parser.Parse(seg.Text)
		if err == nil {
			continue
		}
		if lexErr := firstLexError(seg.Text); lexErr != nil {
			err = lexErr
		}
		diagnostic := analysis.Diagnostic{Message: err.Error()}
		var token ast.Loc
		var parseErr *parser.ParseError
		if errors.As(err, &parseErr) {
			diagnostic.Message = parseErr.Message
			token = tokenAt(seg.Text, parseErr.Position)
		}
		diagnostic.Start = positions.At(seg.ByteStart + token.Start)
		if token.End > token.Start {
			diagnostic.End = positions.At(seg.ByteStart + token.End)
		}
		diagnostics = append(diagnostics, diagnostic)
	}
	return diagnostics
}

// tokenAt returns the range of the token of statement that holds offset or, when
// only spaces and comments follow offset, of the last one before it. A token
// the lexer cannot read is a range of no length.
func tokenAt(statement string, offset int) ast.Loc {
	l := parser.NewLexer(statement)
	var last ast.Loc
	for {
		tok := l.NextToken()
		if l.Err() != nil || tok.Kind == parser.TokInvalid {
			return ast.Loc{Start: offset, End: offset}
		}
		if tok.Kind == parser.TokEOF {
			return last
		}
		last = ast.Loc{Start: tok.Start, End: tok.End}
		if offset < tok.End {
			return ast.Loc{Start: max(offset, tok.Start), End: tok.End}
		}
	}
}
