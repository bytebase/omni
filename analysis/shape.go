package analysis

import "strings"

// StatementShape returns statement with its string and numeric literals
// replaced by ? and without the comments and whitespace that do not separate
// words, so statements that differ only in those share a shape. Everything else
// keeps its text, including identifiers, their case, double-quoted text, which
// MySQL's ANSI_QUOTES makes an identifier, and the hints and executable comments
// that isKeptComment lists. A statement with text the scan does not follow, such
// as an unclosed quote, an Oracle q'{...}' string, a dollar-quoted string, a
// nested comment, or a quote in brackets, is its own shape, because a quote in
// that text could make the scan read the statement's clauses as a literal.
// mysqlFamily applies the MySQL-family rules that a backslash escapes the next
// character of a quoted string, that # starts a line comment, and that -- starts
// one only before whitespace or a control character.
func StatementShape(statement string, mysqlFamily bool) string {
	var b strings.Builder
	space := false
	// Whitespace is kept between words, where ? counts as a word, and in - - so that it never reads
	// as a comment marker.
	isWord := func(c byte) bool { return c == '?' || isWordByte(c) }
	write := func(c byte) {
		if space && b.Len() > 0 {
			if last := b.String()[b.Len()-1]; (isWord(last) && isWord(c)) || (last == '-' && c == '-') {
				b.WriteByte(' ')
			}
		}
		space = false
		b.WriteByte(c)
	}
	for i := 0; i < len(statement); {
		c := statement[i]
		switch {
		case c == '\'':
			word := wordBefore(statement, i)
			if strings.EqualFold(word, "q") || strings.EqualFold(word, "nq") {
				return statement
			}
			// PostgreSQL E'...' and CockroachDB b'...' strings escape with backslashes too.
			end, closed := quotedEnd(statement, i, mysqlFamily || strings.EqualFold(word, "e") || strings.EqualFold(word, "b"))
			if !closed {
				return statement
			}
			i = end
			write('?')
		case c == '$' && !mysqlFamily && (i == 0 || !isWordByte(statement[i-1])) && isDollarQuoteStart(statement[i:]):
			return statement
		case c == '[':
			// A SQL Server bracketed identifier, where ]] continues it, or an array subscript, keeps its text.
			end := i + 1
			for end < len(statement) && (statement[end] != ']' || (end+1 < len(statement) && statement[end+1] == ']')) {
				if statement[end] == ']' {
					end++
				}
				end++
			}
			if end >= len(statement) || strings.ContainsAny(statement[i+1:end], `'"`) {
				return statement
			}
			write(c)
			b.WriteString(statement[i+1 : end+1])
			i = end + 1
		case c == '"' || c == '`':
			end, closed := quotedEnd(statement, i, mysqlFamily && c == '"')
			if !closed {
				return statement
			}
			write(c)
			b.WriteString(statement[i+1 : end])
			i = end
		case (strings.HasPrefix(statement[i:], "--") && (!mysqlFamily || i+2 == len(statement) || statement[i+2] <= ' ')) ||
			strings.HasPrefix(statement[i:], "/*") || (mysqlFamily && c == '#'):
			end := commentEnd(statement, i)
			if c == '/' && strings.Contains(statement[i+2:end], "/*") {
				return statement
			}
			if isKeptComment(statement[i:end]) {
				write(c)
				b.WriteString(statement[i+1 : end])
			} else {
				space = true
			}
			i = end
		case c >= '0' && c <= '9' && (i == 0 || !isWordByte(statement[i-1])):
			if end := numberEnd(statement, i, mysqlFamily); end >= 0 {
				i = end
				write('?')
				break
			}
			// A word that starts with digits but is not a number, such as [2024_orders], is an identifier.
			for i < len(statement) && isWordByte(statement[i]) {
				write(statement[i])
				i++
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v':
			space = true
			i++
		default:
			write(c)
			i++
		}
	}
	return b.String()
}

// wordBefore returns the word that ends at offset end of statement.
func wordBefore(statement string, end int) string {
	start := end
	for start > 0 && isWordByte(statement[start-1]) {
		start--
	}
	return statement[start:end]
}

// isDollarQuoteStart reports whether text starts with a dollar-quote delimiter, such as $$ or $tag$.
func isDollarQuoteStart(text string) bool {
	end := 1
	for end < len(text) && text[end] != '$' && isWordByte(text[end]) && (end > 1 || text[end] < '0' || text[end] > '9') {
		end++
	}
	return end < len(text) && text[end] == '$'
}

// isKeptComment reports whether a comment changes how a statement runs: an optimizer hint, such as
// /*+ ... */ or Oracle's --+ ..., or a MySQL, MariaDB, or TiDB executable comment, such as
// /*!80000 ... */, /*M!100100 ... */, or /*T![feature] ... */.
func isKeptComment(comment string) bool {
	for _, prefix := range []string{"/*+", "--+", "/*!", "/*M!", "/*T!"} {
		if strings.HasPrefix(comment, prefix) {
			return true
		}
	}
	return false
}

// commentEnd returns the offset just past the comment that starts at start: past the newline that
// ends a -- or # comment, which keeps the next line out of the comment's copied text, or past the */
// that closes a /* comment, or the end of the statement when it does not close.
func commentEnd(statement string, start int) int {
	if statement[start] != '/' {
		if end := strings.IndexByte(statement[start:], '\n'); end >= 0 {
			return start + end + 1
		}
		return len(statement)
	}
	if end := strings.Index(statement[start+2:], "*/"); end >= 0 {
		return start + 2 + end + 2
	}
	return len(statement)
}

// numberEnd returns the offset just past the number that starts at start, or -1 when the word there
// is not a number: a decimal, or a 0x hexadecimal or 0b binary integer. Outside mysqlFamily, where
// words such as 0X1F, 0o17, and 1_000 are identifiers, it also reads uppercase prefixes, PostgreSQL's
// 0o octal integers, and _ between digits.
func numberEnd(statement string, start int, mysqlFamily bool) int {
	isDigit := func(i int, digits string) bool {
		return i < len(statement) && (strings.IndexByte(digits, statement[i]) >= 0 || (!mysqlFamily && statement[i] == '_'))
	}
	prefixDigits := ""
	if start+1 < len(statement) && statement[start] == '0' {
		switch c := statement[start+1]; {
		case c == 'x' || (c == 'X' && !mysqlFamily):
			prefixDigits = "0123456789abcdefABCDEF"
		case c == 'b' || (c == 'B' && !mysqlFamily):
			prefixDigits = "01"
		case (c == 'o' || c == 'O') && !mysqlFamily:
			prefixDigits = "01234567"
		default:
		}
	}
	i := start
	if prefixDigits != "" {
		i += 2
		for isDigit(i, prefixDigits) {
			i++
		}
		if i == start+2 {
			return -1
		}
	} else {
		for isDigit(i, "0123456789.") {
			i++
		}
		if i < len(statement) && (statement[i] == 'e' || statement[i] == 'E') {
			exponent := i + 1
			if exponent < len(statement) && (statement[exponent] == '+' || statement[exponent] == '-') {
				exponent++
			}
			if isDigit(exponent, "0123456789") {
				i = exponent
				for isDigit(i, "0123456789") {
					i++
				}
			}
		}
	}
	if i < len(statement) && isWordByte(statement[i]) {
		return -1
	}
	return i
}

// quotedEnd returns the offset just past the quoted text that starts at start, where a doubled
// quote continues the text, and so does an escaped quote with backslashEscapes. It reports false
// when the text never closes.
func quotedEnd(statement string, start int, backslashEscapes bool) (int, bool) {
	quote := statement[start]
	for i := start + 1; i < len(statement); i++ {
		switch {
		case backslashEscapes && statement[i] == '\\':
			i++
		case statement[i] != quote:
		case i+1 < len(statement) && statement[i+1] == quote:
			i++
		default:
			return i + 1, true
		}
	}
	return len(statement), false
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}
