package ddlcorpus

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/bytebase/omni/enginetest/grammar"
)

// A Scope is grammar.tsv: the forms of a release's grammar the corpus's
// cases must reach. They are every form of a root, and of each rule a form
// in scope names, short of the stops; an exempt form is out of scope, and
// so are the rules only it names.
type Scope struct {
	Roots  []string
	Stops  map[string]string // a rule, and why its forms are no DDL's own
	Exempt map[string]string // a form, and why no case reaches it
}

// LoadScope reads grammar.tsv in dir.
func LoadScope(dir string) (*Scope, error) {
	s := &Scope{Stops: map[string]string{}, Exempt: map[string]string{}}
	path := filepath.Join(dir, "grammar.tsv")
	err := ReadTSV(path, 3, func(line int, cells []string) error {
		kind, name, why := cells[0], cells[1], cells[2]
		if kind != "root" && why == "" {
			return fmt.Errorf("%s:%d: a %s says why", path, line, kind)
		}
		switch kind {
		case "root":
			s.Roots = append(s.Roots, name)
		case "stop":
			s.Stops[name] = why
		case "exempt":
			s.Exempt[name] = why
		default:
			return fmt.Errorf("%s:%d: kind %q: want root, stop or exempt", path, line, kind)
		}
		return nil
	})
	return s, err
}

// Forms are the forms of g in scope, in the order the walk from the roots
// meets them, and used are the roots, stops and exempt forms of the scope
// that g has.
func (s *Scope) Forms(g *grammar.Grammar) (forms []string, used map[string]bool) {
	used = map[string]bool{}
	seen := map[string]bool{}
	queue := append([]string(nil), s.Roots...)
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if seen[r] {
			continue
		}
		seen[r] = true
		if _, ok := s.Stops[r]; ok {
			used[r] = true
			continue
		}
		alts, ok := g.Forms(r)
		if !ok {
			continue
		}
		used[r] = true
		for _, f := range alts {
			text := f.String()
			if _, ok := s.Exempt[text]; ok {
				used[text] = true
				continue
			}
			forms = append(forms, text)
			queue = append(queue, f.Rules...)
		}
	}
	return forms, used
}

// FormsText is a target's forms file: each form its cases reached, with
// the first case that reached it.
func FormsText(rec *Recording) string {
	first := map[string]string{}
	for _, g := range rec.Cases {
		for _, f := range rec.Forms[g.ID] {
			if _, ok := first[f]; !ok {
				first[f] = g.ID
			}
		}
	}
	forms := make([]string, 0, len(first))
	for f := range first {
		forms = append(forms, f)
	}
	sort.Strings(forms)
	var b strings.Builder
	for _, f := range forms {
		fmt.Fprintf(&b, "%s\t%s\n", f, first[f])
	}
	return b.String()
}

// ParseForms reads a forms file's forms.
func ParseForms(text string) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		form, _, _ := strings.Cut(line, "\t")
		out[form] = true
	}
	return out
}

// CheckForms holds the forms a release's cases reached to the ones in
// scope: each form in scope is reached, and each form reached is one the
// grammar has (has). name is the release, as problems write it.
func CheckForms(name string, scope []string, reached map[string]bool, has func(form string) bool) []string {
	var problems []string
	var missing []string
	for _, f := range scope {
		if !reached[f] {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		problems = append(problems, fmt.Sprintf("%s: no case reaches %d forms in grammar.tsv's scope: write a case for each, or exempt it:\n\t%s",
			name, len(missing), strings.Join(missing, "\n\t")))
	}
	var unknown []string
	for f := range reached {
		if !has(f) {
			unknown = append(unknown, f)
		}
	}
	sort.Strings(unknown)
	if len(unknown) > 0 {
		problems = append(problems, fmt.Sprintf("%s: the cases reached %d forms the grammar has not, so the two are read otherwise:\n\t%s",
			name, len(unknown), strings.Join(unknown, "\n\t")))
	}
	return problems
}

// GrammarHas reports whether g has a form, as Scope.Forms writes one.
func GrammarHas(g *grammar.Grammar) func(form string) bool {
	return func(form string) bool {
		rule, _, _ := strings.Cut(form, ": ")
		alts, _ := g.Forms(rule)
		return slices.ContainsFunc(alts, func(a grammar.Form) bool { return a.String() == form })
	}
}

// UnusedScope lists the rows of the scope no release's grammar has, given
// each release's used (Forms).
func UnusedScope(s *Scope, used ...map[string]bool) []string {
	var out []string
	anywhere := func(name string) bool {
		for _, u := range used {
			if u[name] {
				return true
			}
		}
		return false
	}
	for _, r := range s.Roots {
		if !anywhere(r) {
			out = append(out, "grammar.tsv: no release's grammar has the root "+r)
		}
	}
	for _, m := range []map[string]string{s.Stops, s.Exempt} {
		names := make([]string, 0, len(m))
		for n := range m {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if !anywhere(n) {
				out = append(out, "grammar.tsv: "+n+" is in no release's scope")
			}
		}
	}
	return out
}
