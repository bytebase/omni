package pgsource

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A Grammar is the rules section of a bison grammar: each nonterminal's
// alternatives.
type Grammar struct {
	Rules map[string]*Rule

	f *srcfile
}

// A Rule is one nonterminal and its alternatives, in source order.
type Rule struct {
	Name string
	Alts []Alt
}

// An Alt is one right-hand side of a rule.
type Alt struct {
	// Symbols are its symbols in order: terminals and nonterminals by name,
	// a character token as written ('('), and "{}" for a mid-rule action,
	// which takes a $n position as bison counts them.
	Symbols []string
	// Action is the C code inside its final action's braces, comments
	// blanked to spaces (literals kept); "" when it has none.
	Action string
	// Line is the line of gram.y where the alternative starts: its first
	// symbol, or its action when it has none.
	Line int

	rule     string
	index    int // in its rule's Alts
	from, to int // its final action's braces, or -1
	// nodes maps each variable the action assigns makeNode(T) to T.
	nodes map[string]string
}

// ReadGrammar reads src/backend/parser/gram.y of the tree at root.
func ReadGrammar(root string) (*Grammar, error) {
	f, err := readSrcfile(root, "backend/parser/gram.y")
	if err != nil {
		return nil, err
	}
	g := readGrammar(f)
	if len(g.Rules) == 0 {
		return nil, fmt.Errorf("%s: no grammar rules", filepath.Join(root, "src", "backend", "parser", "gram.y"))
	}
	return g, nil
}

// ref names an alternative as rule:index.
func (a *Alt) ref() string { return a.rule + ":" + strconv.Itoa(a.index) }

func readGrammar(f *srcfile) *Grammar {
	g := &Grammar{f: f, Rules: map[string]*Rule{}}
	code := f.code
	i, end := f.actions[0], f.actions[1]
	skip := func() {
		for i < end && isSpace(code[i]) {
			i++
		}
	}
	ident := func() string {
		j := i
		for j < end && isIdent(code[j]) {
			j++
		}
		s := string(code[i:j])
		i = j
		return s
	}
	for i < end {
		skip()
		if i >= end || !isIdent(code[i]) {
			i++
			continue
		}
		name := ident()
		skip()
		if i >= end || code[i] != ':' {
			continue
		}
		i++
		alt := &Alt{rule: name, from: -1, to: -1, Line: -1}
		start := func(at int) {
			if alt.Line < 0 {
				alt.Line = f.line(at)
			}
		}
	rule:
		for i < end {
			skip()
			if i >= end {
				break
			}
			c := code[i]
			switch {
			case isIdent(c):
				start(i)
				alt.Symbols = append(alt.Symbols, ident())
			case c == '\'':
				start(i)
				j := i + 1
				for j < end && code[j] != '\'' {
					j++
				}
				alt.Symbols = append(alt.Symbols, string(f.src[i:j+1]))
				i = j + 1
			case c == '{':
				start(i)
				close := matchForward(code, i)
				if close < 0 {
					return g
				}
				k := close + 1
				for k < end && isSpace(code[k]) {
					k++
				}
				if k < end && (code[k] == '|' || code[k] == ';') {
					alt.from, alt.to = i, close
				} else {
					alt.Symbols = append(alt.Symbols, "{}")
				}
				i = close + 1
			case c == '%':
				i++
				if ident() == "prec" {
					skip()
					ident()
				}
			case c == '|' || c == ';':
				if alt.Line < 0 {
					alt.Line = f.line(i)
				}
				g.add(alt)
				i++
				if c == ';' {
					break rule
				}
				alt = &Alt{rule: name, from: -1, to: -1, Line: -1}
			default:
				i++
			}
		}
	}
	return g
}

// actionText is code[from+1:to] with literals restored from src: the code
// view blanks comments and literal contents alike, and only the comments
// should stay blank.
func actionText(f *srcfile, from, to int) string {
	var b strings.Builder
	var quote byte
	for i := from + 1; i < to; i++ {
		c := f.code[i]
		switch {
		case quote != 0:
			b.WriteByte(f.src[i])
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

var (
	makeNodeRE  = regexp.MustCompile(`([A-Za-z_]\w*)\s*=\s*makeNode\(\s*([A-Za-z_]\w*)\s*\)`)
	assignRE    = regexp.MustCompile(`([A-Za-z_]\w*)\s*->\s*([A-Za-z_]\w*)\s*=\s*([^;=][^;]*);`)
	dollarRE    = regexp.MustCompile(`^\$(\d+)$`)
	resultRE    = regexp.MustCompile(`\$\$\s*=\s*([^;]+);`)
	constantRE  = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	charConstRE = regexp.MustCompile(`^'.'$`)
)

func (g *Grammar) add(alt *Alt) {
	alt.nodes = map[string]string{}
	if alt.from >= 0 {
		alt.Action = actionText(g.f, alt.from, alt.to)
		for _, m := range makeNodeRE.FindAllStringSubmatch(string(g.f.code[alt.from:alt.to]), -1) {
			alt.nodes[m[1]] = m[2]
		}
	}
	r := g.Rules[alt.rule]
	if r == nil {
		r = &Rule{Name: alt.rule}
		g.Rules[alt.rule] = r
	}
	alt.index = len(r.Alts)
	r.Alts = append(r.Alts, *alt)
}

// assigned returns, for each alternative that builds node, the values its
// action assigns to field of that node: constants, char literals, or the
// constants a $k nonterminal yields.
func (g *Grammar) assigned(node string, fields ...string) map[*Alt][]string {
	out := map[*Alt][]string{}
	for _, r := range g.Rules {
		for i := range r.Alts {
			alt := &r.Alts[i]
			if alt.from < 0 {
				continue
			}
			built := false
			for _, t := range alt.nodes {
				built = built || t == node
			}
			if !built {
				continue
			}
			out[alt] = nil
			code := string(g.f.code[alt.from:alt.to])
			for _, m := range assignRE.FindAllStringSubmatchIndex(code, -1) {
				v, field := code[m[2]:m[3]], code[m[4]:m[5]]
				if alt.nodes[v] != node || !contains(fields, field) {
					continue
				}
				val := strings.TrimSpace(string(g.f.src[alt.from+m[6] : alt.from+m[7]]))
				out[alt] = append(out[alt], g.values(alt, val)...)
			}
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// values resolves a value an action assigns: a constant, a char literal, or
// $k, the values the k-th symbol's rule yields as $$.
func (g *Grammar) values(alt *Alt, val string) []string {
	if constantRE.MatchString(val) || charConstRE.MatchString(val) {
		return []string{val}
	}
	m := dollarRE.FindStringSubmatch(val)
	if m == nil {
		return nil
	}
	k, _ := strconv.Atoi(m[1])
	if k < 1 || k > len(alt.Symbols) {
		return nil
	}
	return g.yields(alt.Symbols[k-1], map[string]bool{})
}

// yields returns the constants rule's alternatives give $$.
func (g *Grammar) yields(rule string, seen map[string]bool) []string {
	if seen[rule] {
		return nil
	}
	seen[rule] = true
	set := map[string]bool{}
	for _, alt := range g.alts(rule) {
		if alt.from < 0 {
			continue
		}
		for _, m := range resultRE.FindAllStringSubmatchIndex(string(g.f.code[alt.from:alt.to]), -1) {
			val := strings.TrimSpace(string(g.f.src[alt.from+m[2] : alt.from+m[3]]))
			if constantRE.MatchString(val) || charConstRE.MatchString(val) {
				set[val] = true
			} else if d := dollarRE.FindStringSubmatch(val); d != nil {
				k, _ := strconv.Atoi(d[1])
				if k >= 1 && k <= len(alt.Symbols) {
					for _, v := range g.yields(alt.Symbols[k-1], seen) {
						set[v] = true
					}
				}
			}
		}
	}
	return sortedKeys(set)
}

// alts returns rule's alternatives.
func (g *Grammar) alts(rule string) []*Alt {
	r := g.Rules[rule]
	if r == nil {
		return nil
	}
	out := make([]*Alt, len(r.Alts))
	for i := range r.Alts {
		out[i] = &r.Alts[i]
	}
	return out
}

// subtypes returns the AT_ values alt's action assigns to a subtype field.
func (g *Grammar) subtypes(alt *Alt) []string {
	if alt.from < 0 {
		return nil
	}
	var out []string
	for _, m := range assignRE.FindAllStringSubmatch(string(g.f.code[alt.from:alt.to]), -1) {
		if v := strings.TrimSpace(m[3]); m[2] == "subtype" && strings.HasPrefix(v, "AT_") {
			out = append(out, v)
		}
	}
	return out
}

// closure returns the rules alt's symbols name, and every rule theirs name.
func (g *Grammar) closure(alt *Alt) map[string]bool {
	seen := map[string]bool{}
	var visit func(string)
	visit = func(rule string) {
		if seen[rule] {
			return
		}
		seen[rule] = true
		for _, a := range g.alts(rule) {
			for _, s := range a.Symbols {
				if _, ok := g.Rules[s]; ok {
					visit(s)
				}
			}
		}
	}
	for _, s := range alt.Symbols {
		if _, ok := g.Rules[s]; ok {
			visit(s)
		}
	}
	return seen
}

// A grammarSource is where the grammar builds a keyword operation: the
// alternatives that build its statement under the keyword, and those that
// build its subcommand.
type grammarSource struct {
	stmt, sub []*Alt
}

func (s *grammarSource) refs() string {
	var out []string
	seen := map[string]bool{}
	for _, a := range append(append([]*Alt(nil), s.stmt...), s.sub...) {
		if r := a.ref(); !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return strings.Join(out, ",")
}

// alterTableKeywords returns, for each relation keyword an ALTER statement
// that builds an AlterTableStmt starts with (its objtype; relkind on 12 and
// 13) and each subcommand the grammar accepts under it, where the grammar
// builds the pair.
func (g *Grammar) alterTableKeywords() map[string]map[string]*grammarSource {
	bySubtype := map[string][]*Alt{}
	for _, r := range g.Rules {
		for i := range r.Alts {
			for _, v := range g.subtypes(&r.Alts[i]) {
				bySubtype[v] = append(bySubtype[v], &r.Alts[i])
			}
		}
	}
	out := map[string]map[string]*grammarSource{}
	for alt, objtypes := range g.assigned("AlterTableStmt", "objtype", "relkind") {
		reach := g.closure(alt)
		for sub, alts := range bySubtype {
			var from []*Alt
			for _, a := range alts {
				if reach[a.rule] {
					from = append(from, a)
				}
			}
			if len(from) == 0 {
				continue
			}
			for _, o := range objtypes {
				if out[o] == nil {
					out[o] = map[string]*grammarSource{}
				}
				src := out[o][sub]
				if src == nil {
					src = &grammarSource{}
					out[o][sub] = src
				}
				src.stmt = append(src.stmt, alt)
				src.sub = append(src.sub, from...)
			}
		}
	}
	for _, m := range out {
		for _, src := range m {
			sortAlts(src.stmt)
			sortAlts(src.sub)
		}
	}
	return out
}

func sortAlts(alts []*Alt) {
	sort.Slice(alts, func(i, j int) bool {
		if alts[i].rule != alts[j].rule {
			return alts[i].rule < alts[j].rule
		}
		return alts[i].index < alts[j].index
	})
}

// renameKeywords returns, for each renameType and each relationType the
// grammar's RenameStmt alternatives pair it with ("" for none), those
// alternatives.
func (g *Grammar) renameKeywords() map[string]map[string]*grammarSource {
	out := map[string]map[string]*grammarSource{}
	ren := g.assigned("RenameStmt", "renameType")
	rel := g.assigned("RenameStmt", "relationType")
	for alt, types := range ren {
		rels := rel[alt]
		if len(rels) == 0 {
			rels = []string{""}
		}
		for _, t := range types {
			if out[t] == nil {
				out[t] = map[string]*grammarSource{}
			}
			for _, r := range rels {
				if out[t][r] == nil {
					out[t][r] = &grammarSource{}
				}
				out[t][r].stmt = append(out[t][r].stmt, alt)
			}
		}
	}
	for _, m := range out {
		for _, src := range m {
			sortAlts(src.stmt)
		}
	}
	return out
}

// types returns the values the grammar assigns to any of fields of node.
func (g *Grammar) types(node string, fields ...string) map[string]bool {
	out := map[string]bool{}
	for _, vs := range g.assigned(node, fields...) {
		for _, v := range vs {
			out[v] = true
		}
	}
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
