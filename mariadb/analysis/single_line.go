package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/parser"
)

var _ analysis.SingleLiner = Engine

// SingleLine lexes statement and joins its tokens with the gaps between them
// put on one line. A statement the lexer fails on has every run of whitespace
// collapsed instead.
func (engine) SingleLine(statement string) (string, error) {
	lexer := parser.NewLexer(statement)
	var b strings.Builder
	end := 0
	for token := lexer.NextToken(); token.Type != 0 && !lexer.Failed(); token = lexer.NextToken() {
		b.WriteString(betweenTokens(statement[end:token.Loc]))
		text := statement[token.Loc:token.End]
		if strings.ContainsAny(text, "\r\n") {
			return "", &analysis.LineBreakError{Token: text}
		}
		b.WriteString(text)
		end = token.End
	}
	if lexer.Failed() {
		return strings.Join(strings.Fields(statement), " "), nil
	}
	b.WriteString(betweenTokens(statement[end:]))
	return strings.TrimSpace(b.String()), nil
}

// betweenTokens returns the whitespace and comments between two tokens with
// each run of whitespace as one space and each line comment as one space. An
// executable comment's opener (/*! or MariaDB's /*M!) and closer stay, as the
// tokens of its body are read as code.
func betweenTokens(gap string) string {
	var b strings.Builder
	space := false
	for i := 0; i < len(gap); {
		switch {
		case gap[i] == '#' || strings.HasPrefix(gap[i:], "--"):
			i += strings.IndexByte(gap[i:]+"\n", '\n')
			space = true
		case strings.HasPrefix(gap[i:], "/*"):
			n := len(gap) - i
			if j := strings.Index(gap[i+2:], "*/"); j >= 0 {
				n = j + 4
			} else if opener := executableOpener(gap[i:]); opener != "" {
				// An executable comment's closer follows its body.
				n = len(opener)
				for i+n < len(gap) && gap[i+n] >= '0' && gap[i+n] <= '9' {
					n++
				}
			}
			if space {
				b.WriteByte(' ')
				space = false
			}
			b.WriteString(strings.Join(strings.Fields(gap[i:i+n]), " "))
			i += n
		case strings.IndexByte(" \t\n\r\v\f", gap[i]) >= 0:
			space = true
			i++
		default:
			if space {
				b.WriteByte(' ')
				space = false
			}
			b.WriteByte(gap[i])
			i++
		}
	}
	if space {
		b.WriteByte(' ')
	}
	return b.String()
}

// executableOpener returns the "/*!" or "/*M!" that gap starts with, or "".
func executableOpener(gap string) string {
	for _, opener := range []string{"/*!", "/*M!"} {
		if strings.HasPrefix(gap, opener) {
			return opener
		}
	}
	return ""
}
