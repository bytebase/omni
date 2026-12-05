package analysis

import "fmt"

// SingleLiner writes a statement on one line, for a tool that reads statements
// with single-line patterns.
type SingleLiner interface {
	// SingleLine returns statement on one line: whitespace between tokens
	// becomes one space and a line comment there is dropped, while each token
	// keeps its own text. A token holding a line break, such as a quoted
	// value, returns a *LineBreakError.
	SingleLine(statement string) (string, error)
}

// LineBreakError reports a token that holds a line break, so its statement
// cannot be written on one line.
type LineBreakError struct {
	// Token is the token's text as written.
	Token string
}

func (e *LineBreakError) Error() string {
	return fmt.Sprintf("quoted value %s spans lines", e.Token)
}
