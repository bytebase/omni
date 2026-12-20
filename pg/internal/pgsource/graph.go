package pgsource

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A graph is the call graph of a tree: every function definition, and what
// each one's code names. An edge is any mention of a function in code (a
// call, or a function passed as an argument, which is how callbacks reach
// RangeVarGetRelidExtended), never one in a comment or literal, and a
// mention of a function-like macro stands for what its body mentions.
type graph struct {
	t      *tree
	nodes  []*fnode
	byName map[string][]*fnode
	macros map[string]string // header macros, by name; a file's own come first
}

// An fnode is one function definition.
type fnode struct {
	file   *srcfile
	fn     *function
	static bool
	ddl    bool
	sites  []int // indexes into tree.sites: the DDL sites it raises

	// kinds are the switches it dispatches by that select what runs on
	// what the walk is for (kindSwitches).
	kinds []*switchStmt
	// passOnly holds the code ranges that run only in some ALTER TABLE
	// passes: if (pass == AT_PASS_X ...) statement.
	passOnly []passRange
	// kindOnly holds the code ranges that run only for some expression
	// kinds: if (pstate->p_expr_kind == EXPR_KIND_X ...) statement. Their
	// passes are the kinds.
	kindOnly []passRange

	mentions map[string]bool // memo of resolved callees over the whole body
}

type passRange struct {
	from, to int
	passes   []string
}

func (n *fnode) String() string { return n.file.rel + ":" + n.fn.name }

// A switchStmt is a switch statement and its arms.
type switchStmt struct {
	family     string // AT_, OBJECT_, T_, class, or "" for any other switch
	open       int    // the body's braces
	close      int
	arms       []arm
	hasDefault bool
}

// An arm is the code under one or more case labels. Labels with no code
// between them share an arm. An arm that ends without break, return,
// continue or goto falls into the next.
type arm struct {
	labels   []string
	from, to int // its code
	falls    bool
}

func (g *graph) node(name string) *fnode {
	for _, n := range g.byName[name] {
		if n.ddl || len(g.byName[name]) == 1 {
			return n
		}
	}
	if ns := g.byName[name]; len(ns) > 0 {
		return ns[0]
	}
	return nil
}

func newGraph(t *tree) (*graph, error) {
	g := &graph{t: t, byName: map[string][]*fnode{}, macros: map[string]string{}}
	if err := g.readHeaderMacros(); err != nil {
		return nil, err
	}
	for _, f := range t.files {
		f.tokenize()
		for i := range f.funcs {
			fn := &f.funcs[i]
			n := &fnode{file: f, fn: fn, ddl: ddlCode(f.rel, fn.name), static: isStatic(f.code, fn.nameAt)}
			n.kinds = kindSwitches(f, fn)
			n.passOnly = passRanges(f, fn, passCondRE, passRE)
			n.kindOnly = passRanges(f, fn, kindCondRE, kindRE)
			g.nodes = append(g.nodes, n)
			g.byName[fn.name] = append(g.byName[fn.name], n)
		}
	}
	// sites, by function
	byFunc := map[string]*fnode{}
	for _, n := range g.nodes {
		byFunc[n.file.rel+"\x00"+n.fn.name] = n
	}
	for i, s := range t.sites {
		if !s.DDL {
			continue
		}
		if n := byFunc[s.File+"\x00"+s.Function]; n != nil {
			n.sites = append(n.sites, i)
		}
	}
	return g, nil
}

// readHeaderMacros reads the function-like macros of src/include.
func (g *graph) readHeaderMacros() error {
	base := filepath.Join(g.t.root, "src", "include")
	return filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || filepath.Ext(p) != ".h" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f := &srcfile{src: b, macros: map[string]string{}}
		newMasker(b, f).feed(0, len(b))
		for k, v := range f.macros {
			if _, ok := g.macros[k]; !ok {
				g.macros[k] = v
			}
		}
		return nil
	})
}

// isStatic reports whether the declaration that names a function at nameAt
// says static: the code since the previous statement or definition.
func isStatic(code []byte, nameAt int) bool {
	i := nameAt - 1
	for i >= 0 && code[i] != ';' && code[i] != '}' && code[i] != '{' {
		i--
	}
	return regexp.MustCompile(`\bstatic\b`).Match(code[i+1 : nameAt])
}

// A token is one identifier of a file's code view.
type token struct {
	off  int
	name string
}

func (f *srcfile) tokenize() {
	if f.tokens != nil {
		return
	}
	code := f.code
	for i := 0; i < len(code); {
		c := code[i]
		if isIdent(c) && !(c >= '0' && c <= '9') {
			j := i
			for j < len(code) && isIdent(code[j]) {
				j++
			}
			if !memberOrVariable(code, i, j) {
				f.tokens = append(f.tokens, token{i, string(code[i:j])})
			}
			i = j
			continue
		}
		if c >= '0' && c <= '9' {
			for i < len(code) && isIdent(code[i]) {
				i++
			}
			continue
		}
		i++
	}
}

// memberOrVariable reports whether the identifier code[i:j] cannot name a
// function: a struct member (after . or ->), or an object a member, a
// subscript or an assignment follows (before ->, ., [ or a lone =). So a
// variable named like a function, LookupOperWithArgs's parameter oper,
// whose uses are oper->objname, is no mention of oper().
func memberOrVariable(code []byte, i, j int) bool {
	k := i - 1
	for k >= 0 && isSpace(code[k]) {
		k--
	}
	if k >= 0 && (code[k] == '.' || code[k] == '>' && k > 0 && code[k-1] == '-') {
		return true
	}
	for j < len(code) && isSpace(code[j]) {
		j++
	}
	if j >= len(code) {
		return false
	}
	switch code[j] {
	case '.', '[':
		return true
	case '-':
		return j+1 < len(code) && code[j+1] == '>'
	case '=':
		return j+1 >= len(code) || code[j+1] != '='
	}
	return false
}

// tokensIn returns the identifiers of code[from:to].
func (f *srcfile) tokensIn(from, to int) []token {
	i := sort.Search(len(f.tokens), func(i int) bool { return f.tokens[i].off >= from })
	j := sort.Search(len(f.tokens), func(i int) bool { return f.tokens[i].off >= to })
	return f.tokens[i:j]
}

// resolve returns the definitions a mention of name in file f means: the
// file's own, else every one another file exports.
func (g *graph) resolve(f *srcfile, name string) []*fnode {
	defs := g.byName[name]
	if len(defs) == 0 {
		return nil
	}
	var out []*fnode
	for _, d := range defs {
		if d.file == f {
			out = append(out, d)
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, d := range defs {
		if !d.static {
			out = append(out, d)
		}
	}
	return out
}

// callees adds to into every function code[from:to] of f names, through
// macros.
func (g *graph) callees(f *srcfile, from, to int, into map[*fnode]bool) {
	for _, tk := range f.tokensIn(from, to) {
		g.mention(f, tk.name, into, 0)
	}
}

func (g *graph) mention(f *srcfile, name string, into map[*fnode]bool, depth int) {
	if defs := g.resolve(f, name); len(defs) > 0 {
		for _, d := range defs {
			into[d] = true
		}
		return
	}
	if depth > 4 {
		return
	}
	body, ok := f.macros[name]
	if !ok {
		body, ok = g.macros[name]
	}
	if !ok {
		return
	}
	for _, id := range identRE.FindAllString(body, -1) {
		if id != name {
			g.mention(f, id, into, depth+1)
		}
	}
}

// switches returns every switch statement in code[from:to], outermost first.
func switches(f *srcfile, from, to int) []*switchStmt {
	var out []*switchStmt
	for _, open := range calls(f.code, from, to, "switch") {
		close := matchForward(f.code, open)
		if close < 0 {
			continue
		}
		j := close + 1
		for j < to && isSpace(f.code[j]) {
			j++
		}
		if j >= to || f.code[j] != '{' {
			continue
		}
		end := matchForward(f.code, j)
		if end < 0 {
			continue
		}
		out = append(out, readSwitch(f, j, end))
	}
	return out
}

var caseRE = regexp.MustCompile(`^(case\b|default\s*:)`)

// readSwitch reads the arms of the switch whose body is code[open..close].
func readSwitch(f *srcfile, open, close int) *switchStmt {
	s := &switchStmt{open: open, close: close}
	code := f.code
	type label struct {
		text     string
		at, body int // the label's start, and where its code starts
	}
	var labels []label
	depth := 0
	for i := open + 1; i < close; i++ {
		switch code[i] {
		case '{', '(', '[':
			depth++
			continue
		case '}', ')', ']':
			depth--
			continue
		}
		if depth != 0 || !isIdent(code[i]) || (i > 0 && isIdent(code[i-1])) {
			continue
		}
		m := caseRE.FindIndex(code[i:min(close, i+16)])
		if m == nil {
			continue
		}
		colon := i + m[1] - 1
		if code[i] == 'c' {
			// case LABEL: the colon that ends the label, outside parentheses
			d := 0
			colon = -1
			for k := i + 4; k < close; k++ {
				switch code[k] {
				case '(':
					d++
				case ')':
					d--
				case ':':
					if d == 0 {
						colon = k
					}
				}
				if colon >= 0 {
					break
				}
			}
			if colon < 0 {
				continue
			}
			// whitespace collapsed, so an OR of flags reads as the
			// argument a caller passes (targetArg)
			labels = append(labels, label{strings.Join(strings.Fields(string(f.src[i+4:colon])), " "), i, colon + 1})
		} else {
			labels = append(labels, label{"default", i, colon + 1})
			s.hasDefault = true
		}
		i = colon
	}
	for k := 0; k < len(labels); k++ {
		a := arm{labels: []string{labels[k].text}, from: labels[k].body}
		for k+1 < len(labels) && strings.TrimSpace(string(code[labels[k].body:labels[k+1].at])) == "" {
			k++
			a.labels = append(a.labels, labels[k].text)
			a.from = labels[k].body
		}
		a.to = close
		if k+1 < len(labels) {
			a.to = labels[k+1].at
			a.falls = !exitRE.Match(code[a.from:a.to])
		}
		s.arms = append(s.arms, a)
	}
	s.family = family(s)
	return s
}

var exitRE = regexp.MustCompile(`\b(break|return|continue|goto)\b`)

// family names what a switch dispatches on, from its labels: AT_ for the
// ALTER TABLE subcommands, OBJECT_ for object types, T_ for node tags,
// class for catalogs (OCLASS_ values before 17, *RelationId after),
// EXPR_KIND_ for the kind of expression the parser analyzes, and ATT_ for
// the relation kinds an ALTER TABLE subcommand allows (ATWrongRelkindError
// before 15 picks its message by the flags its caller passes).
func family(s *switchStmt) string {
	count := map[string]int{}
	n := 0
	for _, a := range s.arms {
		for _, l := range a.labels {
			if l == "default" {
				continue
			}
			n++
			switch {
			case strings.HasPrefix(l, "AT_"):
				count["AT_"]++
			case strings.HasPrefix(l, "OBJECT_"):
				count["OBJECT_"]++
			case strings.HasPrefix(l, "T_"):
				count["T_"]++
			case strings.HasPrefix(l, "OCLASS_") || strings.HasSuffix(l, "RelationId"):
				count["class"]++
			case strings.HasPrefix(l, "EXPR_KIND_"):
				count["EXPR_KIND_"]++
			case strings.HasPrefix(l, "ATT_"):
				count["ATT_"]++
			}
		}
	}
	for fam, c := range count {
		if c >= 3 && c*2 >= n {
			return fam
		}
	}
	return ""
}

// kindSwitches returns the switches of fn that dispatch on an ALTER TABLE
// subcommand, an object type, a catalog, an expression kind or the relation
// kinds a subcommand allows, outermost first: the reach walk enters only
// the arms of what it walks for.
func kindSwitches(f *srcfile, fn *function) []*switchStmt {
	var out []*switchStmt
	for _, s := range switches(f, fn.open, fn.close) {
		if s.family == "AT_" || s.family == "OBJECT_" || s.family == "class" || s.family == "EXPR_KIND_" || s.family == "ATT_" {
			out = append(out, s)
		}
	}
	return out
}

var (
	ifRE       = regexp.MustCompile(`\bif\s*\(`)
	passRE     = regexp.MustCompile(`\bAT_PASS_[A-Z_]+\b`)
	passCondRE = regexp.MustCompile(`\bpass\s*==`)
	kindRE     = regexp.MustCompile(`\bEXPR_KIND_[A-Z_]+\b`)
	kindCondRE = regexp.MustCompile(`p_expr_kind\s*==`)
)

// passRanges reads the statements of fn whose if condition compares with
// cond and names values: the ALTER TABLE passes (ATRewriteCatalogs runs
// ATPostAlterTypeCleanup only after the pass of ALTER COLUMN TYPE and, from
// 17, SET EXPRESSION), or the expression kinds (parse_relation.c refuses a
// system column only in a check constraint or a generation expression).
func passRanges(f *srcfile, fn *function, cond, values *regexp.Regexp) []passRange {
	var out []passRange
	body := f.code[fn.open:fn.close]
	for _, m := range ifRE.FindAllIndex(body, -1) {
		open := fn.open + m[1] - 1
		close := matchForward(f.code, open)
		if close < 0 {
			continue
		}
		text := f.code[open:close]
		if !cond.Match(text) {
			continue
		}
		passes := values.FindAllString(string(text), -1)
		if len(passes) == 0 {
			continue
		}
		j := close + 1
		for j < fn.close && isSpace(f.code[j]) {
			j++
		}
		end := j
		if j < fn.close && f.code[j] == '{' {
			end = matchForward(f.code, j)
		} else {
			for d := 0; end < fn.close; end++ {
				c := f.code[end]
				if c == '(' || c == '{' || c == '[' {
					d++
				} else if c == ')' || c == '}' || c == ']' {
					d--
				} else if c == ';' && d == 0 {
					break
				}
			}
		}
		if end > j {
			out = append(out, passRange{j, end, passes})
		}
	}
	return out
}
