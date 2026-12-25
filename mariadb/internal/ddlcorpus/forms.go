package ddlcorpus

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
)

// FormsText is a target's forms file: each form its cases reached, and the
// first case of each family that reached it, so that a recording of some
// families leaves what the others reached. old is the file before the
// recording, and kept says which of its cases stay.
func FormsText(old string, rec *ddlcorpus.Recording, kept func(id string) bool) string {
	reached := map[string][]string{} // form -> cases
	for line := range strings.Lines(old) {
		form, cases, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		for _, id := range strings.Fields(cases) {
			if kept(id) {
				reached[form] = append(reached[form], id)
			}
		}
	}
	first := map[[2]string]bool{} // form and family
	for _, g := range rec.Cases {
		for _, f := range rec.Forms[g.ID] {
			if !first[[2]string{f, g.Family}] {
				first[[2]string{f, g.Family}] = true
				reached[f] = append(reached[f], g.ID)
			}
		}
	}
	var b strings.Builder
	for _, f := range slices.Sorted(maps.Keys(reached)) {
		slices.Sort(reached[f])
		fmt.Fprintf(&b, "%s\t%s\n", f, strings.Join(reached[f], " "))
	}
	return b.String()
}

// The release build says which grammar rule it reduces by, by number
// (gdb/forms.py). bison numbers the alternatives of a grammar in source
// order from 1, and an action in the middle of one is a rule of its own,
// numbered before the alternative it stands in.

// A yaccRule is one of bison's numbered rules.
type yaccRule struct {
	form   string // the alternative as grammar.Form writes it; "" for a mid-rule action
	length int    // how many symbols it reduces, mid-rule actions included
}

// grammarOf is the condition sql_yacc.yy is built under for each parser: it
// holds the default grammar and the one of sql_mode=ORACLE.
var grammarOf = map[string]string{"MYSQLparse": "MARIADB", "ORAparse": "ORACLE"}

// yaccRules numbers the rules of one of sql_yacc.yy's grammars, as bison
// does: rules[n-1] is rule n.
func yaccRules(src, parser string) ([]yaccRule, error) {
	src, err := grammar.Conditional(src, grammarOf[parser])
	if err != nil {
		return nil, err
	}
	toks, err := yaccTokens(src)
	if err != nil {
		return nil, err
	}
	var rules []yaccRule
	var lhs string
	var symbols []string
	length, action := 0, false // of the alternative being read; an action was the last thing in it
	symbol := func(s string) {
		if action {
			rules = append(rules, yaccRule{})
			length++
			action = false
		}
		length++
		symbols = append(symbols, s)
	}
	end := func() {
		if lhs == "" {
			return
		}
		body := "%empty"
		if len(symbols) > 0 {
			body = strings.Join(symbols, " ")
		}
		rules = append(rules, yaccRule{lhs + ": " + body, length})
		symbols, length, action = nil, 0, false
	}
	for i := 0; i < len(toks); i++ {
		switch t := toks[i]; {
		case i+1 < len(toks) && toks[i+1] == ":" && t != "|":
			end()
			lhs = t
			i++
		case t == "|":
			end()
		case t == ";":
		case t == "{":
			if action {
				// Two actions in a row: the first is in the middle.
				rules = append(rules, yaccRule{})
				length++
			}
			action = true
		default:
			symbol(t)
		}
	}
	end()
	return rules, nil
}

// yaccTokens reads the grammar section of a bison file: names, literals,
// ":", "|", ";", and "{" for a whole action. Comments, %prec with its token,
// %empty, a <type> and a [name] are dropped.
func yaccTokens(src string) ([]string, error) {
	_, src, ok := strings.Cut(src, "\n%%\n")
	if !ok {
		return nil, fmt.Errorf("the grammar has no %%%% line")
	}
	src, _, _ = strings.Cut(src, "\n%%\n")
	var out []string
	name := func(c byte) bool {
		return c == '_' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	word := func(i int) int {
		for i < len(src) && name(src[i]) {
			i++
		}
		return i
	}
	for i := 0; i < len(src); {
		c := src[i]
		if j := yaccSkip(src, i); j > i {
			if c == '"' || c == '\'' {
				out = append(out, src[i:j])
			}
			i = j
			continue
		}
		switch {
		case name(c):
			j := word(i)
			out = append(out, src[i:j])
			i = j
		case c == '%':
			j := word(i + 1)
			if src[i:j] == "%prec" {
				for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n') {
					j++
				}
				if k := yaccSkip(src, j); k > j {
					j = k
				} else {
					j = word(j)
				}
			}
			i = j
		case c == '<' || c == '[':
			j := strings.IndexByte(src[i:], c+2) // ">" and "]"
			if j < 0 {
				return nil, fmt.Errorf("%q does not close", c)
			}
			i += j + 1
		case c == '{':
			depth, j := 0, i
			for j < len(src) {
				if k := yaccSkip(src, j); k > j {
					j = k
					continue
				}
				if src[j] == '{' {
					depth++
				} else if src[j] == '}' {
					depth--
				}
				j++
				if depth == 0 {
					break
				}
			}
			if depth != 0 {
				return nil, fmt.Errorf("an action does not close")
			}
			out = append(out, "{")
			i = j
		case c == ':' || c == '|' || c == ';':
			out = append(out, string(c))
			i++
		default:
			i++
		}
	}
	return out, nil
}

// yaccSkip is the end of the comment or the quoted text at i, or i when
// neither starts there.
func yaccSkip(src string, i int) int {
	switch {
	case strings.HasPrefix(src[i:], "/*"):
		if j := strings.Index(src[i+2:], "*/"); j >= 0 {
			return i + 2 + j + 2
		}
		return len(src)
	case strings.HasPrefix(src[i:], "//"):
		if j := strings.IndexByte(src[i:], '\n'); j >= 0 {
			return i + j
		}
		return len(src)
	case i < len(src) && (src[i] == '"' || src[i] == '\''):
		for j := i + 1; j < len(src); j++ {
			if src[j] == '\\' {
				j++
			} else if src[j] == src[i] {
				return j + 1
			}
		}
		return len(src)
	}
	return i
}

// checkLengths holds the rules a grammar gives to the lengths the server's
// parser has for them (yyr2, whose first two entries are no rule's of the
// file): a grammar of another release, or a rule numbered otherwise than
// bison numbers it, shows as another length.
func checkLengths(rules []yaccRule, yyr2 []int) error {
	if len(yyr2) < len(rules)+2 {
		return fmt.Errorf("the server's parser has %d rules, and the grammar %d", len(yyr2)-2, len(rules))
	}
	for i, r := range rules {
		if yyr2[i+2] != r.length {
			return fmt.Errorf("rule %d (%s) has %d symbols in the grammar, and %d in the server", i+1, r.form, r.length, yyr2[i+2])
		}
	}
	return nil
}
