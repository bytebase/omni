package ddlcorpus

import (
	"fmt"
	"regexp"
	"strings"
)

// A template is a statement with markers: what the generator may vary.
//
//	{rel.t_plain}        a top-level object, written qualified
//	{srv_plain}          a schema, or an object of a kind with no schema
//	{rel.t_plain.b}      a column, constraint, trigger, rule or policy, by name
//	{fn.f_plain:sig}     a function, written with its signature
//	{new.column:a2}      a name the statement creates, and the kind it creates
//	{type:integer}       a value: a type, an expression (expr:), a storage
//	                     option list (opts:) or a collation (coll:)
//	[IF EXISTS]          a clause, written only when a mutation turns it on:
//	                     IF EXISTS, IF NOT EXISTS, OR REPLACE, CASCADE, ONLY
//
// Text outside a marker is written as it stands.
type template struct {
	toks []token
}

type tokKind int

const (
	tText tokKind = iota
	tObject
	tChild
	tFunc
	tNew
	tValue
	tClause
)

type token struct {
	kind  tokKind
	text  string // tText: the text; tClause: the clause; tNew: the name; tValue: the value
	path  string // tObject, tChild, tFunc: the path; tNew: the kind; tValue: the value's kind
	space string // tClause: the space written with it when on
	lead  bool   // tClause: the space goes before it
}

var (
	marker = regexp.MustCompile(`\{(?:new\.([a-z_]+):([A-Za-z0-9_]+)|(type|expr|opts|coll):([^}]*)|([a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)?)(:sig)?|([a-z_][a-z0-9_]*))\}`)
	clause = regexp.MustCompile(`\[(IF EXISTS|IF NOT EXISTS|OR REPLACE|CASCADE|ONLY)\]`)
)

func parseTemplate(s string) template {
	var t template
	for s != "" {
		mi := marker.FindStringSubmatchIndex(s)
		ci := clause.FindStringSubmatchIndex(s)
		switch {
		case mi == nil && ci == nil:
			t.toks = append(t.toks, token{kind: tText, text: s})
			s = ""
		case ci == nil || (mi != nil && mi[0] < ci[0]):
			if mi[0] > 0 {
				t.toks = append(t.toks, token{kind: tText, text: s[:mi[0]]})
			}
			m := func(i int) string {
				if mi[2*i] < 0 {
					return ""
				}
				return s[mi[2*i]:mi[2*i+1]]
			}
			switch {
			case m(1) != "":
				t.toks = append(t.toks, token{kind: tNew, path: m(1), text: m(2)})
			case m(3) != "":
				t.toks = append(t.toks, token{kind: tValue, path: m(3), text: m(4)})
			case m(7) != "":
				t.toks = append(t.toks, token{kind: tObject, path: m(7)})
			case m(6) != "":
				t.toks = append(t.toks, token{kind: tFunc, path: m(5)})
			case strings.Count(m(5), ".") == 2:
				t.toks = append(t.toks, token{kind: tChild, path: m(5)})
			default:
				t.toks = append(t.toks, token{kind: tObject, path: m(5)})
			}
			s = s[mi[1]:]
		default:
			tok := token{kind: tClause, text: s[ci[2]:ci[3]]}
			before, after := s[:ci[0]], s[ci[1]:]
			switch {
			case strings.HasPrefix(after, " "):
				tok.space = " "
				after = after[1:]
			case strings.HasSuffix(before, " "):
				tok.space, tok.lead = " ", true
				before = before[:len(before)-1]
			}
			if before != "" {
				t.toks = append(t.toks, token{kind: tText, text: before})
			}
			t.toks = append(t.toks, tok)
			s = after
		}
	}
	return t
}

// A rendering is how a template is written: what each marker writes, and
// which clauses are on.
type rendering struct {
	subst   map[string]string // "obj:path", "child:path", "func:path", "new:name", "value:<index>"
	clauses map[int]bool      // token index -> on
	added   bool              // a clause is on: the statement may be one the release's grammar lacks
}

func (r rendering) with(key, value string) rendering {
	m := map[string]string{}
	for k, v := range r.subst {
		m[k] = v
	}
	m[key] = value
	return rendering{subst: m, clauses: r.clauses, added: r.added}
}

func (r rendering) on(idx ...int) rendering {
	m := map[int]bool{}
	for k, v := range r.clauses {
		m[k] = v
	}
	for _, i := range idx {
		m[i] = true
	}
	return rendering{subst: r.subst, clauses: m, added: r.added || len(idx) > 0}
}

// write writes the template, resolving each marker against the fixture's
// objects. It fails on a reference the fixture doesn't hold, so a typo
// never becomes a missing-object case.
func (t template) write(objs *Objects, r rendering) (string, error) {
	var b strings.Builder
	for i, tok := range t.toks {
		switch tok.kind {
		case tText:
			b.WriteString(tok.text)
		case tObject:
			if _, err := objs.Top(tok.path); err != nil {
				return "", err
			}
			if v, ok := r.subst["obj:"+tok.path]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.path)
			}
		case tChild:
			if _, err := objs.Child(tok.path); err != nil {
				return "", err
			}
			if v, ok := r.subst["child:"+tok.path]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(lastPart(tok.path))
			}
		case tFunc:
			sig, err := signature(objs, tok.path)
			if err != nil {
				return "", err
			}
			if v, ok := r.subst["func:"+tok.path]; ok {
				sig = v
			}
			// After AGGREGATE the grammar writes no arguments as (*)
			// (aggr_args), so a routine of none swapped in keeps parsing.
			if strings.HasSuffix(sig, "()") && strings.HasSuffix(strings.ToUpper(strings.TrimRight(b.String(), " ")), "AGGREGATE") {
				sig = strings.TrimSuffix(sig, "()") + "(*)"
			}
			b.WriteString(sig)
		case tNew:
			if v, ok := r.subst["new:"+tok.text]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.text)
			}
		case tValue:
			if v, ok := r.subst[fmt.Sprintf("value:%d", i)]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.text)
			}
		case tClause:
			if r.clauses[i] {
				if tok.lead {
					b.WriteString(tok.space + tok.text)
				} else {
					b.WriteString(tok.text + tok.space)
				}
			}
		}
	}
	return b.String(), nil
}

// signature is a function's path written with its argument types.
func signature(objs *Objects, path string) (string, error) {
	var sigs []string
	for _, x := range objs.byPath[path] {
		if x.Kind == "function" {
			_, sig, _ := strings.Cut(x.Detail, " ")
			sigs = append(sigs, sig)
		}
	}
	switch len(sigs) {
	case 0:
		return "", fmt.Errorf("the fixture has no function %s", path)
	case 1:
		return sigs[0], nil
	default:
		return "", fmt.Errorf("%s names %d functions; a marker needs one", path, len(sigs))
	}
}

func lastPart(path string) string {
	return path[strings.LastIndex(path, ".")+1:]
}

func schemaOf(path string) string {
	s, _, _ := strings.Cut(path, ".")
	return s
}

// clauseIndexes lists the tokens of a clause, in order.
func (t template) clauseIndexes(text string) []int {
	var idx []int
	for i, tok := range t.toks {
		if tok.kind == tClause && tok.text == text {
			idx = append(idx, i)
		}
	}
	return idx
}

// distinct lists the paths of a kind of marker, in order of appearance.
func (t template) distinct(kind tokKind) []string {
	var out []string
	seen := map[string]bool{}
	for _, tok := range t.toks {
		key := tok.path
		if kind == tNew {
			key = tok.text
		}
		if tok.kind == kind && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	return out
}

// marked reports whether the template has a marker.
func (t template) marked() bool {
	for _, tok := range t.toks {
		if tok.kind != tText {
			return true
		}
	}
	return false
}
