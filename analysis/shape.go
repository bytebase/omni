package analysis

import "strings"

// ShapeToken is a token of a statement, the bytes [Start, End) of its text, as the engine's lexer
// reads it.
type ShapeToken struct {
	Start, End int
	// Literal reports whether the token is a string or numeric literal.
	Literal bool
}

// StatementShape returns statement as its tokens, in order and within statement, joined by single
// spaces, with each literal written as ?, so statements share a shape exactly when they differ only
// in literals, spacing, and comments. A run of comments between tokens keeps its text when it holds
// an optimizer hint, such as /*+ ... */ or Oracle's --+ ..., or a MySQL, MariaDB, or TiDB
// executable comment opener, such as /*!80000, /*M!100100, or /*T![feature], or the */ that closes
// one, because those change how the statement runs.
func StatementShape(statement string, tokens []ShapeToken) string {
	var b strings.Builder
	write := func(text string) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(text)
	}
	// executable holds while an executable comment the shape kept the opener of is open.
	executable := false
	writeGap := func(gap string) {
		keep := executable && strings.Contains(gap, "*/")
		opener := -1
		for _, marker := range []string{"/*+", "--+", "/*!", "/*M!", "/*T!"} {
			if i := strings.LastIndex(gap, marker); i >= 0 {
				keep = true
				if marker != "/*+" && marker != "--+" {
					opener = max(opener, i)
				}
			}
		}
		if keep {
			write(strings.TrimSpace(gap))
			executable = opener > strings.LastIndex(gap, "*/") || executable && !strings.Contains(gap, "*/")
		}
	}
	end := 0
	for _, token := range tokens {
		writeGap(statement[end:token.Start])
		if token.Literal {
			write("?")
		} else {
			write(statement[token.Start:token.End])
		}
		end = token.End
	}
	writeGap(statement[end:])
	return b.String()
}
