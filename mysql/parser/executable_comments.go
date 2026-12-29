package parser

// ExecutableComment is a conditional SQL comment. [Start, End) is its
// byte range in the input, including the opener and closing delimiter.
// Skipped reports whether the selected server ignores the body.
type ExecutableComment struct {
	Start, End int
	Skipped    bool
}

// ExecutableComments returns conditional comments in source order under
// the default lexer settings. An ordinary comment, string or quoted name
// containing comment syntax does not count.
func ExecutableComments(sql string) ([]ExecutableComment, error) {
	return LexOptions{}.ExecutableComments(sql)
}

// ExecutableComments uses the same quoting and version rules as Tokenize.
// It reports each outer comment once. A lexical error, including a missing
// closing delimiter, returns an error instead of a partial list.
func (mode LexOptions) ExecutableComments(sql string) ([]ExecutableComment, error) {
	var comments []ExecutableComment
	l := mode.NewLexer(sql)
	l.comments = &comments
	for l.NextToken().Type != tokEOF {
		if l.Failed() {
			break
		}
	}
	if err := (&Parser{lexer: l}).lexerError(); err != nil {
		return nil, err
	}
	return comments, nil
}

func (l *Lexer) recordComment(start, end int, skipped bool) {
	if l.comments != nil {
		*l.comments = append(*l.comments, ExecutableComment{Start: start, End: end, Skipped: skipped})
	}
}
