package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// A FormExemption takes a form, or every form of an operation, out of the
// form check (design §7): what no success case can set, with its reason.
type FormExemption struct {
	Op     string
	Form   string // a form as pgsource.Forms writes it, or * for all of the operation's
	Reason string // transformation, out-of-scope, refused or no-effect
	Case   string // for refused and no-effect, the case that shows it
	Note   string
	Line   int
}

var formReasons = map[string]bool{"transformation": true, "out-of-scope": true, "refused": true, "no-effect": true}

// ReadFormExemptions reads forms.tsv in a corpus directory; none is no
// exemption. A refused or no-effect entry names a case of its operation.
func ReadFormExemptions(c *Corpus, dir string) ([]FormExemption, error) {
	path := filepath.Join(dir, "forms.tsv")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	ops := map[string]string{} // case -> operation
	for _, f := range c.Families {
		for _, cs := range f.Cases {
			ops[cs.ID] = cs.Op
		}
	}
	var out []FormExemption
	err := ddlcorpus.ReadTSV(path, 5, func(line int, cells []string) error {
		e := FormExemption{Op: cells[0], Form: cells[1], Reason: cells[2], Case: cells[3], Note: cells[4], Line: line}
		if !formReasons[e.Reason] {
			return fmt.Errorf("reason %q is not one of transformation, out-of-scope, refused, no-effect", e.Reason)
		}
		if e.Reason == "refused" || e.Reason == "no-effect" {
			if op, ok := ops[e.Case]; !ok || op != e.Op {
				return fmt.Errorf("a %s entry names a case of %s that shows it, and %q is not one", e.Reason, e.Op, e.Case)
			}
		}
		out = append(out, e)
		return nil
	})
	return out, err
}

// CheckForms is the form check (design §7): for each operation the cases
// run, the forms the newest release's grammar can write (forms, from
// pgsource.Forms for that release's source) that no case set while
// succeeding and changing the catalog, less those exempt lists. An
// exemption whose form a success case sets is stale and reported too. Each
// case's tree is read from the newest of recs its range takes, so a case
// limited to older releases counts as well; a release before
// FirstTreeRelease prints none. It reports nothing unless recs hold the
// newest release, whose grammar forms is.
func CheckForms(recs []*Recording, forms map[string][]string, exempt []FormExemption) []string {
	newest := Releases[len(Releases)-1]
	byRelease := map[int]*Recording{}
	for _, rec := range recs {
		if rec != nil && rec.Release >= FirstTreeRelease {
			byRelease[rec.Release] = rec
		}
	}
	if byRelease[newest] == nil {
		return nil
	}
	// Every case of the run, once, with the answer of the newest release
	// that ran it.
	var cases []Generated
	answer := map[string]*Answer{}
	from := map[string]int{}
	for r := newest; r >= FirstTreeRelease; r-- {
		rec := byRelease[r]
		if rec == nil {
			continue
		}
		for _, g := range rec.Cases {
			if _, ok := answer[g.ID]; ok {
				continue
			}
			cases = append(cases, g)
			answer[g.ID] = rec.Answers[g.ID]
			from[g.ID] = r
		}
	}
	seen := map[string]map[string]bool{}
	var problems []string
	for _, g := range cases {
		if Interaction(g.Op) {
			continue // its forms are its operations' own cases' to set
		}
		if seen[g.Op] == nil {
			seen[g.Op] = map[string]bool{}
		}
		a := answer[g.ID]
		if a == nil || a.Code != "" || len(a.Changes) == 0 {
			continue
		}
		tree, err := ParseNodeTree(a.Tree)
		if err != nil {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d, %s: %v", from[g.ID], g.ID, err))
			continue
		}
		for _, f := range FormFacts(tree) {
			seen[g.Op][f] = true
		}
	}
	ops := make([]string, 0, len(seen))
	for op := range seen {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	for _, op := range ops {
		want, ok := forms[op]
		if !ok {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d: %q is not an operation of the release's table", newest, op))
			continue
		}
		exempted := map[string]bool{}
		for _, e := range exempt {
			if e.Op != op {
				continue
			}
			if e.Form == "*" {
				if len(seen[op]) > 0 {
					problems = append(problems, fmt.Sprintf("PostgreSQL %d: forms.tsv:%d exempts every form of %s, and a case of it succeeds", newest, e.Line, op))
				}
				for _, f := range want {
					exempted[f] = true
				}
				continue
			}
			if seen[op][e.Form] {
				problems = append(problems, fmt.Sprintf("PostgreSQL %d: forms.tsv:%d exempts %s of %s, and a successful case sets it", newest, e.Line, e.Form, op))
			}
			exempted[e.Form] = true
		}
		var missing []string
		for _, f := range want {
			if !seen[op][f] && !exempted[f] {
				missing = append(missing, f)
			}
		}
		if len(missing) > 0 {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d, %s: %d of %d forms set by no successful case: %s",
				newest, op, len(missing), len(want), strings.Join(missing, " ")))
		}
	}
	return problems
}
