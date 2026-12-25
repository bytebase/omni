package ddlcorpus

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// A Template is a statement with markers: what a generator may vary.
//
//	{rel.t_plain}        an object, written by its path
//	{rel.t_plain.b}      an object's part: a column, an index, a constraint,
//	                     a trigger, by name
//	{fn.f_plain:sig}     a routine, written with its signature
//	{new.column:a2}      a name the statement creates, and the kind it creates
//	{type:integer}       a value, after its kind: which kinds there are is the
//	                     engine's (Dialect.Values); it may hold anything but a }
//	[IF EXISTS]          a clause, written only when a mutation turns it on;
//	                     which clauses a template may hold is the engine's
//
// Text outside a marker is written as it stands.
type Template struct {
	Toks []Token
}

type TokKind int

const (
	Text TokKind = iota
	Object
	Child
	Func
	New
	Value
	Clause
)

type Token struct {
	Kind  TokKind
	Text  string // Text: the text; Clause: the clause; New: the name; Value: the value
	Path  string // Object, Child, Func: the path; New: the kind; Value: the value's kind
	space string // Clause: the space written with it when on
	lead  bool   // Clause: the space goes before it
}

// valueKinds are the kinds of value of an engine that lists none: a type, an
// expression, an option list and a collation.
var valueKinds = []string{"type", "expr", "opts", "coll"}

// markers is the expression of each list of words ParseTemplate was given,
// compiled once.
var markers sync.Map // expression -> *regexp.Regexp

// markerOf is an expression that holds one of words between two parts.
func markerOf(before string, words []string, after string) *regexp.Regexp {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = regexp.QuoteMeta(w)
	}
	expr := before + strings.Join(quoted, "|") + after
	if re, ok := markers.Load(expr); ok {
		return re.(*regexp.Regexp)
	}
	re, _ := markers.LoadOrStore(expr, regexp.MustCompile(expr))
	return re.(*regexp.Regexp)
}

// ParseTemplate reads a template whose clause markers are clauses, and whose
// values are of the kinds of values; nil for a type, an expression (expr), an
// option list (opts) and a collation (coll). A marker it does not know stays
// text.
func ParseTemplate(s string, clauses, values []string) Template {
	if len(values) == 0 {
		values = valueKinds
	}
	marker := markerOf(`\{(?:new\.([a-z_]+):([A-Za-z0-9_]+)|(`, values, `):([^}]*)|([A-Za-z_][A-Za-z0-9_]*\.[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)?)(:sig)?|([a-z_][a-z0-9_]*))\}`)
	var clause *regexp.Regexp
	if len(clauses) > 0 {
		clause = markerOf(`\[(`, clauses, `)\]`)
	}
	var t Template
	for s != "" {
		mi := marker.FindStringSubmatchIndex(s)
		var ci []int
		if clause != nil {
			ci = clause.FindStringSubmatchIndex(s)
		}
		switch {
		case mi == nil && ci == nil:
			t.Toks = append(t.Toks, Token{Kind: Text, Text: s})
			s = ""
		case ci == nil || (mi != nil && mi[0] < ci[0]):
			if mi[0] > 0 {
				t.Toks = append(t.Toks, Token{Kind: Text, Text: s[:mi[0]]})
			}
			m := func(i int) string {
				if mi[2*i] < 0 {
					return ""
				}
				return s[mi[2*i]:mi[2*i+1]]
			}
			switch {
			case m(1) != "":
				t.Toks = append(t.Toks, Token{Kind: New, Path: m(1), Text: m(2)})
			case m(3) != "":
				t.Toks = append(t.Toks, Token{Kind: Value, Path: m(3), Text: m(4)})
			case m(7) != "":
				t.Toks = append(t.Toks, Token{Kind: Object, Path: m(7)})
			case m(6) != "":
				t.Toks = append(t.Toks, Token{Kind: Func, Path: m(5)})
			case strings.Count(m(5), ".") == 2:
				t.Toks = append(t.Toks, Token{Kind: Child, Path: m(5)})
			default:
				t.Toks = append(t.Toks, Token{Kind: Object, Path: m(5)})
			}
			s = s[mi[1]:]
		default:
			tok := Token{Kind: Clause, Text: s[ci[2]:ci[3]]}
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
				t.Toks = append(t.Toks, Token{Kind: Text, Text: before})
			}
			t.Toks = append(t.Toks, tok)
			s = after
		}
	}
	return t
}

var unreadValue = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*):`)

// unread is the kind of a value marker the template holds as text, since
// ParseTemplate was not given its kind; "" for none.
func (t Template) unread() string {
	for _, tok := range t.Toks {
		if m := unreadValue.FindStringSubmatch(tok.Text); tok.Kind == Text && m != nil {
			return m[1]
		}
	}
	return ""
}

// A Resolver says what a template's markers name: it fails on a reference
// the fixture does not hold, so a typo never becomes a missing-object case.
type Resolver interface {
	Object(path string) error
	Child(path string) error
	Signature(path string) (string, error)
}

// A SignatureSpeller is a Resolver whose grammar spells a routine's
// signature by the text before it, as PostgreSQL's writes an aggregate of
// no arguments as (*): Write asks it of every routine it writes, one a
// rendering swaps in too.
type SignatureSpeller interface {
	SpellSignature(sig, before string) string
}

// A Rendering is how a template is written: what each marker writes, and
// which clauses are on.
type Rendering struct {
	Subst   map[string]string // "obj:path", "child:path", "func:path", "new:name", "value:<index>"
	Clauses map[int]bool      // token index -> on
	Added   bool              // a clause is on: the statement may be one the release's grammar lacks
}

// With is the rendering with one marker written otherwise.
func (r Rendering) With(key, value string) Rendering {
	m := map[string]string{}
	for k, v := range r.Subst {
		m[k] = v
	}
	m[key] = value
	return Rendering{Subst: m, Clauses: r.Clauses, Added: r.Added}
}

// On is the rendering with clauses turned on.
func (r Rendering) On(idx ...int) Rendering {
	m := map[int]bool{}
	for k, v := range r.Clauses {
		m[k] = v
	}
	for _, i := range idx {
		m[i] = true
	}
	return Rendering{Subst: r.Subst, Clauses: m, Added: r.Added || len(idx) > 0}
}

// Write writes the template, resolving each marker.
func (t Template) Write(res Resolver, r Rendering) (string, error) {
	var b strings.Builder
	for i, tok := range t.Toks {
		switch tok.Kind {
		case Text:
			b.WriteString(tok.Text)
		case Object:
			if err := res.Object(tok.Path); err != nil {
				return "", err
			}
			if v, ok := r.Subst["obj:"+tok.Path]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.Path)
			}
		case Child:
			if err := res.Child(tok.Path); err != nil {
				return "", err
			}
			if v, ok := r.Subst["child:"+tok.Path]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(LastPart(tok.Path))
			}
		case Func:
			sig, err := res.Signature(tok.Path)
			if err != nil {
				return "", err
			}
			if v, ok := r.Subst["func:"+tok.Path]; ok {
				sig = v
			}
			if sp, ok := res.(SignatureSpeller); ok {
				sig = sp.SpellSignature(sig, b.String())
			}
			b.WriteString(sig)
		case New:
			if v, ok := r.Subst["new:"+tok.Text]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.Text)
			}
		case Value:
			if v, ok := r.Subst[fmt.Sprintf("value:%d", i)]; ok {
				b.WriteString(v)
			} else {
				b.WriteString(tok.Text)
			}
		case Clause:
			if r.Clauses[i] {
				if tok.lead {
					b.WriteString(tok.space + tok.Text)
				} else {
					b.WriteString(tok.Text + tok.space)
				}
			}
		}
	}
	return b.String(), nil
}

// LastPart is the last name of a dotted path.
func LastPart(path string) string {
	return path[strings.LastIndex(path, ".")+1:]
}

// ParentOf is a part's object: "rel.t_plain" for "rel.t_plain.b".
func ParentOf(path string) string {
	return path[:max(strings.LastIndex(path, "."), 0)]
}

// ClauseIndexes lists the tokens of a clause, in order.
func (t Template) ClauseIndexes(text string) []int {
	var idx []int
	for i, tok := range t.Toks {
		if tok.Kind == Clause && tok.Text == text {
			idx = append(idx, i)
		}
	}
	return idx
}

// clausesOf lists, for each place a marker of a kind writes a name (a
// path, or a new name), the last token of the clause written before it.
func (t Template) clausesOf(clause string, kind TokKind, name string) []int {
	var out []int
	last := -1
	for i, tok := range t.Toks {
		written := tok.Path
		if kind == New {
			written = tok.Text
		}
		switch {
		case tok.Kind == Clause && tok.Text == clause:
			last = i
		case tok.Kind == kind && written == name && last >= 0:
			out = append(out, last)
		}
	}
	return out
}

// Distinct lists the paths of a kind of marker, in order of appearance; for
// New, the names.
func (t Template) Distinct(kind TokKind) []string {
	var out []string
	seen := map[string]bool{}
	for _, tok := range t.Toks {
		key := tok.Path
		if kind == New {
			key = tok.Text
		}
		if tok.Kind == kind && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	return out
}

// Marked reports whether the template has a marker.
func (t Template) Marked() bool {
	for _, tok := range t.Toks {
		if tok.Kind != Text {
			return true
		}
	}
	return false
}
