package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/parser"
)

// Split cuts a script into the statements a caller executes. A segment's text
// keeps the trailing ';' the engine splits on, because that is the text a
// caller logs and executes. A segment with no statement — a lone ';',
// whitespace, a comment — is reported with Empty set, so a caller that accounts
// for every delimiter sees one entry per ';'.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

// splitScript is Split, which never fails, for this package's own callers.
func splitScript(script string) []analysis.Statement {
	segments := parser.Split(script)
	if len(segments) == 0 {
		return nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, segment := range segments {
		text := segment.Text
		end := segment.ByteEnd
		if end < len(script) && script[end] == ';' {
			text = script[segment.ByteStart : end+1]
			end++
		}
		statements = append(statements, analysis.Statement{
			Text:  text,
			Empty: segment.Empty(),
			Start: segment.ByteStart,
			End:   end,
		})
	}
	return statements
}

// firstLexError returns the first lexical error the whole of text carries, as
// a ParseError, or nil. ValidateQuery and resolveQuerySpan check the whole
// text before splitting, so they report an unterminated literal or comment as
// the lexer names it.
func firstLexError(text string) error {
	l := parser.NewLexer(text)
	for l.NextToken().Kind != tokEOF {
	}
	errs := l.Errors()
	if len(errs) == 0 {
		return nil
	}
	return &parser.ParseError{Position: errs[0].Loc.Start, End: errs[0].Loc.End, Message: errs[0].Msg}
}
