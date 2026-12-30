package completion

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/parser"
)

// The parser keeps no tree of a query, and the statement at a caret is rarely a
// whole one, so completion reads the shape of a statement from its tokens: which
// bracket closes which, where a query's clauses, set operations and pipe stages
// start, and what its WITH and FROM name. Nothing here fails: what a token does
// not fit is stepped over.

// placeholder stands in the tokens for the word at the caret.
const placeholder = "omni_completion_caret"

// token is a token of the statement. word is an unquoted word in upper case and
// name what an identifier spells; both are empty for another token.
type token struct {
	parser.Token
	word, name string
}

// span is a range of tokens, hi excluded.
type span struct{ lo, hi int }

// outline is a statement's tokens with the placeholder at the caret.
type outline struct {
	toks  []token
	match []int // the bracket that closes the one at an index, or len(toks)
	caret int
	open  []int // the brackets open at the caret, the outermost first
}

func newOutline(before, after []parser.Token) *outline {
	o := &outline{caret: len(before)}
	add := func(t parser.Token) {
		tok := token{Token: t}
		switch {
		case t.Kind == parser.TokBackquoted:
			tok.name = strings.ReplaceAll(strings.Trim(t.Text, "`"), "``", "`")
			if len(t.Text) > 2 {
				tok.name = strings.ReplaceAll(t.Text[1:len(t.Text)-1], "``", "`")
			}
		case t.Kind.IsIdentifier():
			tok.name, tok.word = t.Text, strings.ToUpper(t.Text)
		}
		o.toks = append(o.toks, tok)
	}
	for _, t := range before {
		add(t)
	}
	add(parser.Token{Kind: parser.TokIdent, Text: placeholder})
	for _, t := range after {
		add(t)
	}
	o.match = make([]int, len(o.toks))
	var open []int
	for i, t := range o.toks {
		o.match[i] = len(o.toks)
		if i == o.caret {
			o.open = slices.Clone(open)
		}
		switch t.Text {
		case "(", "[":
			open = append(open, i)
		case ")", "]":
			if len(open) > 0 {
				o.match[open[len(open)-1]] = i
				open = open[:len(open)-1]
			}
		}
	}
	return o
}

func (o *outline) in(i int) bool { return i >= 0 && i < len(o.toks) }

// is reports whether the words come at i.
func (o *outline) is(i int, words ...string) bool {
	for k, w := range words {
		if !o.in(i+k) || o.toks[i+k].word != w {
			return false
		}
	}
	return true
}

func (o *outline) oneOf(i int, words map[string]bool) bool {
	return o.in(i) && words[o.toks[i].word]
}

func (o *outline) text(i int) string {
	if !o.in(i) {
		return ""
	}
	return o.toks[i].Text
}

func (o *outline) isName(i int) bool { return o.in(i) && o.toks[i].name != "" }

// next steps over the token at i, or over the brackets it opens.
func (o *outline) next(i int) int {
	if t := o.text(i); t == "(" || t == "[" {
		return min(o.match[i]+1, len(o.toks))
	}
	return i + 1
}

// at returns the token of s that is the caret or the bracket holding it, -1
// when the caret is outside s.
func (o *outline) at(s span) int {
	if o.caret < s.lo || o.caret >= s.hi {
		return -1
	}
	for _, b := range o.open {
		if b >= s.lo {
			return b
		}
	}
	return o.caret
}

// find returns the first index of s, outside brackets, that ok holds for, or
// s.hi.
func (o *outline) find(s span, ok func(i int) bool) int {
	for i := s.lo; i < s.hi; i = o.next(i) {
		if ok(i) {
			return i
		}
	}
	return s.hi
}

// split cuts s at the commas outside brackets.
func (o *outline) split(s span) []span {
	var out []span
	for s.lo < s.hi {
		end := o.find(s, func(i int) bool { return o.text(i) == "," })
		out = append(out, span{s.lo, end})
		s.lo = end + 1
	}
	return out
}

// declarations cuts s at the commas between columns: outside brackets, and
// outside the angle brackets of a STRUCT or a MAP.
func (o *outline) declarations(s span) []span {
	var out []span
	depth := 0
	for _, item := range o.split(s) {
		if depth > 0 {
			out[len(out)-1].hi = item.hi
		} else {
			out = append(out, item)
		}
		for i := item.lo; i < item.hi; i = o.next(i) {
			switch t := o.text(i); {
			case t == "<" && (o.is(i-1, "STRUCT") || o.is(i-1, "MAP") || o.is(i-1, "ARRAY")):
				depth++
			case strings.Trim(t, ">") == "" && t != "":
				depth = max(depth-len(t), 0)
			}
		}
	}
	return out
}

// chain reads a dotted name at i and returns its parts and the token after it.
func (o *outline) chain(i int) ([]string, int) {
	if !o.isName(i) {
		return nil, i
	}
	parts := []string{o.toks[i].name}
	for i++; o.text(i) == "." && o.isName(i+1); i += 2 {
		parts = append(parts, o.toks[i+1].name)
	}
	return parts, i
}

// caretChain returns where the name holding the caret starts and the parts
// before the caret.
func (o *outline) caretChain() (int, []string) {
	i := o.caret
	var qualifier []string
	for i >= 2 && o.text(i-1) == "." && o.isName(i-2) {
		i -= 2
		qualifier = append([]string{o.toks[i].name}, qualifier...)
	}
	return i, qualifier
}

// startsQuery reports whether a query starts at i.
func (o *outline) startsQuery(i int) bool {
	for o.text(i) == "(" {
		i++
	}
	switch {
	case o.is(i, "SELECT"), o.is(i, "VALUES"), o.is(i, "FROM"), o.is(i, "TABLE") && o.isName(i+1), o.is(i, "MAP"), o.is(i, "REDUCE"):
		return o.text(i+1) != "." && o.text(i+1) != "," && o.text(i+1) != ")" && !(o.is(i, "MAP") && o.text(i+1) == "(")
	case o.is(i, "WITH"):
		return o.isName(i + 1)
	}
	return false
}

// cte is a query a WITH names.
type cte struct {
	name    string
	columns []string
	body    span
}

// query is a query's WITH and the operands of its set operations.
type query struct {
	ctes      []cte
	recursive bool
	body      int // the token after the WITH
	operands  []span
}

func (o *outline) query(s span) query {
	q := query{}
	i := s.lo
	if o.is(i, "WITH") {
		i++
		if o.is(i, "RECURSIVE") && o.isName(i+1) && !o.is(i+1, "AS") {
			q.recursive = true
			i++
		}
		for o.isName(i) && i < s.hi {
			c := cte{name: o.toks[i].name}
			i++
			if o.text(i) == "(" && !o.startsQuery(i+1) {
				for _, item := range o.split(span{i + 1, o.match[i]}) {
					c.columns = append(c.columns, o.toks[item.lo].name)
				}
				i = o.next(i)
			}
			i = o.find(span{i, s.hi}, func(i int) bool {
				return o.text(i) == "(" || o.text(i) == "," || o.is(i, "SELECT")
			})
			if o.text(i) == "(" {
				c.body = span{i + 1, min(o.match[i], s.hi)}
				i = o.next(i)
			}
			q.ctes = append(q.ctes, c)
			if o.text(i) != "," {
				break
			}
			i++
		}
	}
	q.body = i
	for i < s.hi {
		end := o.find(span{i, s.hi}, o.isSetOperation)
		q.operands = append(q.operands, span{i, end})
		i = end + 1
		if o.is(i, "ALL") || o.is(i, "DISTINCT") {
			i++
		}
	}
	return q
}

// isSetOperation reports whether the token at i joins two queries, rather than
// names something, starts a pipe stage or cuts columns from a star.
func (o *outline) isSetOperation(i int) bool {
	if !o.is(i, "UNION") && !o.is(i, "INTERSECT") && !o.is(i, "EXCEPT") && !o.is(i, "MINUS") {
		return false
	}
	if t := o.text(i - 1); t == "." || o.is(i-1, "AS") || o.in(i-1) && o.toks[i-1].Kind == parser.TokOperatorPipe {
		return false
	}
	return o.text(i-1) != "*" || o.text(i+1) != "(" || o.startsQuery(i+1)
}

// stages cuts a set operation's operand at its pipe operators.
func (o *outline) stages(s span) []span {
	var out []span
	for s.lo <= s.hi {
		end := o.find(s, func(i int) bool { return o.toks[i].Kind == parser.TokOperatorPipe })
		out = append(out, span{s.lo, end})
		if end == s.hi {
			break
		}
		s.lo = end + 1
	}
	return out
}

// clause is a clause of a query: the words that start it, and what follows them.
type clause struct {
	word string
	span
}

// clauses cuts a query without set operations or pipes into its clauses.
func (o *outline) clauses(s span) []clause {
	var out []clause
	for i := s.lo; i < s.hi; {
		word, n := o.clauseAt(i, s.lo)
		if n == 0 {
			i = o.next(i)
			continue
		}
		if len(out) > 0 {
			out[len(out)-1].hi = i
		}
		out = append(out, clause{word, span{i + n, s.hi}})
		i += n
	}
	return out
}

// nameWords come before a name in a query.
var nameWords = map[string]bool{"SELECT": true, "DISTINCT": true, "FROM": true, "JOIN": true, "BY": true, "LATERAL": true, "WITH": true}

// noOperandWords go on after an operand, so that the word before them is one.
var noOperandWords = map[string]bool{
	"AS": true, "FROM": true, "WHERE": true, "HAVING": true, "GROUP": true, "ORDER": true, "SORT": true, "CLUSTER": true, "DISTRIBUTE": true,
	"ON": true, "USING": true, "JOIN": true, "INNER": true, "CROSS": true, "FULL": true, "SEMI": true, "ANTI": true, "NATURAL": true,
	"LATERAL": true, "PIVOT": true, "UNPIVOT": true, "TABLESAMPLE": true, "UNION": true, "INTERSECT": true, "EXCEPT": true, "MINUS": true,
	"AND": true, "OR": true, "IS": true, "IN": true, "LIKE": true, "ILIKE": true, "RLIKE": true, "BETWEEN": true, "ASC": true, "DESC": true,
}

// startsOperand reports whether an expression can start at i.
func (o *outline) startsOperand(i int) bool {
	if !o.in(i) || o.oneOf(i, noOperandWords) || (o.is(i, "LEFT") || o.is(i, "RIGHT")) && o.text(i+1) != "(" {
		return false
	}
	switch o.text(i) {
	case ",", ")", "]", ";", ".", "=", "==", "<", ">", "<=", ">=", "<>", "!=", "<=>", "/", "%", "||", "|", "&", "^", "|>", "::":
		return false
	}
	return true
}

func (o *outline) clauseAt(i, lo int) (string, int) {
	w := o.toks[i].word
	if w == "" || o.text(i+1) == "." || i > lo && (o.text(i-1) == "." || o.is(i-1, "AS")) {
		return "", 0
	}
	switch w {
	case "SELECT", "VALUES", "TABLE":
		if w == "SELECT" || i == lo {
			return w, 1
		}
	case "FROM":
		if o.is(i-1, "DISTINCT") && (o.is(i-2, "IS") || o.is(i-2, "NOT")) {
			return "", 0
		}
		return w, 1
	case "WHERE", "HAVING":
		if o.startsOperand(i + 1) {
			return w, 1
		}
	case "LIMIT", "OFFSET", "QUALIFY": // or the name of a table or a column
		if o.startsOperand(i+1) && o.text(i-1) != "," && !o.oneOf(i-1, nameWords) {
			return w, 1
		}
	case "GROUP", "ORDER", "SORT", "CLUSTER", "DISTRIBUTE":
		if o.is(i+1, "BY") {
			return w, 2
		}
	case "WINDOW":
		if o.isName(i+1) && o.is(i+2, "AS") {
			return w, 1
		}
	case "INSERT":
		if i > lo && (o.is(i+1, "INTO") || o.is(i+1, "OVERWRITE")) {
			return w, 1
		}
	}
	return "", 0
}
