package catalog

import (
	"regexp"
	"strings"

	"github.com/bytebase/omni/pg/parser"
)

// canonicalIndexKeyExpression returns one index key expression in the shape
// pg_get_indexdef(oid, col, true) prints, which is an index_elem the renderer
// can write verbatim into a CREATE INDEX key list:
//
//   - a bare column identifier (`id`, `"Name"`, but not a keyword such as
//     `true` that ColId rejects) or a bare function call (`lower(name)`) is
//     returned unchanged;
//   - anything else is an a_expr and is wrapped in one pair of parentheses.
//
// Redundant outer parentheses are collapsed first, so `((a + b))` and `a + b`
// both become `(a + b)`. Canonical input round-trips unchanged. The renderer
// applies it because an older sync stored expression keys without their outer
// parentheses (BYT-9261), and such snapshots are still persisted.
func canonicalIndexKeyExpression(s string) string {
	s = strings.TrimSpace(s)
	inner, pairs := s, 0
	for {
		stripped, ok := stripMatchedOuterParens(inner)
		if !ok {
			break
		}
		inner = strings.TrimSpace(stripped)
		pairs++
	}
	switch {
	case inner == "" || isBareColumnIdent(inner) || isBareFunctionCall(inner):
		return inner
	case pairs == 1:
		// Keep the text pg_get_indexdef printed, such as the newline it
		// writes before CASE.
		return s
	default:
		return "(" + inner + ")"
	}
}

// stripMatchedOuterParens returns s without its outermost '(' ')' pair iff
// those parens enclose the entire expression.
func stripMatchedOuterParens(s string) (string, bool) {
	if len(s) < 2 || s[0] != '(' || closingParenEnd(s, 0) != len(s) {
		return s, false
	}
	return s[1 : len(s)-1], true
}

// closingParenEnd returns the offset just past the ')' that closes the '(' at
// s[open], or -1 if it is unclosed. It matches lexer tokens, so parentheses in
// string literals, quoted identifiers, dollar-quoted strings and comments do
// not count.
func closingParenEnd(s string, open int) int {
	lex := parser.NewLexerRange(s, open, len(s))
	depth := 0
	for {
		tok := lex.NextToken()
		if tok.Type == 0 || lex.Err != nil {
			return -1
		}
		switch tok.Type {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return tok.End
			}
		}
	}
}

// reBareColumnIdent matches an unquoted identifier: PostgreSQL accepts Unicode
// letters, and `$` after the first character. Misreading such a column as an
// expression would wrap it, which PRIMARY KEY and UNIQUE emission reject.
var reBareColumnIdent = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_$]*$`)

// isBareColumnIdent reports whether s is a simple identifier, unquoted
// (`name`) or double-quoted (`"Name"`, `"has ""quote"" inside"`).
func isBareColumnIdent(s string) bool {
	s = strings.TrimSpace(s)
	if reBareColumnIdent.MatchString(s) {
		// index_elem's ColId takes unreserved and col_name keywords only, so
		// `true` or `null` is an expression that needs its parentheses.
		kw := parser.LookupKeyword(s)
		return kw == nil || kw.Category == parser.UnreservedKeyword || kw.Category == parser.ColNameKeyword
	}
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return false
	}
	inner := s[1 : len(s)-1]
	if inner == "" {
		return false
	}
	for i := 0; i < len(inner); i++ {
		if inner[i] != '"' {
			continue
		}
		if i+1 < len(inner) && inner[i+1] == '"' {
			i++
			continue
		}
		return false
	}
	return true
}

// isBareFunctionCall reports whether s is an identifier, optionally
// schema-qualified, followed by a parenthesized argument list whose '('
// matches the last ')' of s. Matching the last ')' keeps a compound such as
// `lower(name) + abs(score)` from reading as a bare call.
func isBareFunctionCall(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || !isIdentStart(s[0]) {
		return false
	}
	i := scanIndexFuncIdent(s, 0)
	// `NOT (a)` and `ARRAY(...)` are not calls. The reserved keywords that do
	// head one, such as CAST, are still valid index_elems once wrapped.
	if parser.IsReservedKeyword(s[:i]) {
		return false
	}
	// An unqualified col_name_keyword heads no func_name, only a
	// func_expr_common_subexpr such as COALESCE(a, b); ROW(a, b) is an a_expr,
	// so let the parser tell them apart.
	if kw := parser.LookupKeyword(s[:i]); kw != nil && kw.Category == parser.ColNameKeyword && (i == len(s) || s[i] != '.') {
		if _, err := parser.Parse("CREATE INDEX i ON t (" + s + ")"); err != nil {
			return false
		}
	}
	if i < len(s) && s[i] == '.' {
		if j := scanIndexFuncIdent(s, i+1); j > i+1 {
			i = j
		} else {
			return false
		}
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] != '(' {
		return false
	}
	return closingParenEnd(s, i) == len(s)
}

// scanIndexFuncIdent returns the index after the ASCII identifier starting at
// pos, or pos if there is none. Unlike isIdentCont it stops at `$`, so a call
// such as `f$x(a)` is wrapped, which is still a valid index_elem.
func scanIndexFuncIdent(s string, pos int) int {
	if pos >= len(s) || !isIdentStart(s[pos]) {
		return pos
	}
	i := pos + 1
	for i < len(s) && (isIdentStart(s[i]) || (s[i] >= '0' && s[i] <= '9')) {
		i++
	}
	return i
}
