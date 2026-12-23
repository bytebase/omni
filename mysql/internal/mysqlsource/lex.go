package mysqlsource

import (
	"strings"
)

// A token is one C++ token, as far as finding functions and the calls in
// them needs: an identifier or keyword, a number, a string or character
// literal (its text with the quotes), or one punctuation character, with
// "::" and "->" kept whole.
type token struct {
	text string
	line int
}

func (t token) ident() bool {
	c := t.text[0]
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func (t token) str() bool { return t.text[0] == '"' }

// lex splits C++ source into tokens. Comments go, and so do preprocessor
// lines; of a conditional, only the first branch is kept (#if 0 keeps its
// #else), so that each branch's braces do not count twice. A line the
// preprocessor continues with a backslash is one line.
func lex(src string) []token {
	var out []token
	line := 1
	// skip counts the conditionals the scan is inside a dropped branch of;
	// depth counts all of them, and taken marks the ones whose kept branch
	// is behind.
	var stack []condState
	dropping := func() bool {
		for _, c := range stack {
			if c.drop {
				return true
			}
		}
		return false
	}
	atLineStart := true
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\n':
			line++
			atLineStart = true
			i++
			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			i++
			continue
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				end = len(src) - i - 2
			}
			line += strings.Count(src[i:i+2+end], "\n")
			i += 2 + end + 2
			continue
		case c == '#' && atLineStart:
			start := i
			for i < len(src) && src[i] != '\n' {
				if src[i] == '\\' && i+1 < len(src) && src[i+1] == '\n' {
					line++
					i += 2
					continue
				}
				if src[i] == '/' && i+1 < len(src) && src[i+1] == '*' {
					end := strings.Index(src[i+2:], "*/")
					if end < 0 {
						end = len(src) - i - 2
					}
					line += strings.Count(src[i:i+2+end], "\n")
					i += 2 + end + 2
					continue
				}
				i++
			}
			stack = directive(src[start:i], stack)
			continue
		}
		atLineStart = false
		var text string
		switch {
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(src) && src[j] != c {
				if src[j] == '\\' {
					j++
				}
				if j < len(src) && src[j] == '\n' {
					line++
				}
				j++
			}
			text = src[i:min(j+1, len(src))]
			i = j + 1
		case c == 'R' && i+1 < len(src) && src[i+1] == '"':
			// A raw string: R"delim( ... )delim".
			open := strings.IndexByte(src[i+2:], '(')
			if open < 0 {
				text, i = "R", i+1
				break
			}
			delim := ")" + src[i+2:i+2+open] + `"`
			end := strings.Index(src[i+2+open:], delim)
			if end < 0 {
				end = len(src) - i - 2 - open - len(delim)
			}
			stop := i + 2 + open + end + len(delim)
			body := src[i:stop]
			line += strings.Count(body, "\n")
			text, i = `"`+body+`"`, stop
		case isIdentStart(c):
			j := i
			for j < len(src) && isIdentPart(src[j]) {
				j++
			}
			text, i = src[i:j], j
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (isIdentPart(src[j]) || src[j] == '.' || src[j] == '\'') {
				j++
			}
			text, i = src[i:j], j
		case c == ':' && i+1 < len(src) && src[i+1] == ':':
			text, i = "::", i+2
		case c == '-' && i+1 < len(src) && src[i+1] == '>':
			text, i = "->", i+2
		default:
			text, i = src[i:i+1], i+1
		}
		if !dropping() {
			out = append(out, token{text: text, line: line})
		}
	}
	return out
}

type condState struct {
	drop  bool // the branch the scan is in is dropped
	taken bool // a branch of this conditional was kept
}

func directive(d string, stack []condState) []condState {
	d = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(d), "#"))
	word := d
	if i := strings.IndexAny(d, " \t("); i >= 0 {
		word = d[:i]
	}
	rest := strings.TrimSpace(strings.TrimPrefix(d, word))
	switch word {
	case "if", "ifdef", "ifndef":
		if word == "if" && (rest == "0" || strings.HasPrefix(rest, "0 ")) {
			return append(stack, condState{drop: true})
		}
		return append(stack, condState{taken: true})
	case "elif", "else":
		if len(stack) == 0 {
			return stack
		}
		top := &stack[len(stack)-1]
		if top.taken {
			top.drop = true
		} else {
			top.drop, top.taken = false, true
		}
	case "endif":
		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
	}
	return stack
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || c >= '0' && c <= '9'
}
