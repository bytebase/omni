package ddlcorpus

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// The unit of the corpus's coverage is a pair: an operation and an error code
// (the design's §8). inventory.tsv says which kinds of element raise a code,
// operations.tsv which kinds each operation takes, and a code is expected of
// every operation that takes one of its kinds. The answers settle most pairs:
// one is reached where an answer of the operation holds the code, and tried
// where an element that raises the code in another operation was written into
// this one and answered something else, or where aims.tsv says that a case was
// written to reach it. waivers.tsv says why the others have no case.

// A codeRow is a row of inventory.tsv: codes that one class of check raises.
type codeRow struct {
	line     int
	codes    []string
	class    string // "ddl", "query", "syntax", "other" or "out:<why>"
	takes    []string
	releases ddlcorpus.Range
	note     string
}

// An operation is a row of operations.tsv.
type operation struct {
	name     string
	takes    []string
	releases ddlcorpus.Range
}

// A pairWaiver is a row of waivers.tsv.
type pairWaiver struct {
	line      int
	operation string // "*" for any
	codes     []string
	releases  ddlcorpus.Range
	class     string
	note      string
}

// pairWaiverClasses are why a pair may have no case.
var pairWaiverClasses = map[string]string{
	"edition":     "the pinned edition does not raise it",
	"platform":    "Windows or Azure alone raises it",
	"setting":     "it takes a setting of the instance",
	"permission":  "it takes a login with fewer permissions",
	"concurrency": "it takes a second session",
	"fault":       "it takes a disk or a page that fails",
	"size":        "it takes more rows, columns or objects than a case should make",
	"first":       "another check answers first",
	"other":       "the operation does not make the check",
	"gap":         "a case could reach it and none does yet",
}

// Coverage is what a corpus's answers say of its pairs.
type Coverage struct {
	operations []operation
	inventory  []codeRow
	waivers    []pairWaiver
	aims       map[string][]string // a case -> the codes it was written to reach
	answered   map[string]bool     // the cases of aims that a release settled by Settle answered
}

// LoadCoverage reads the lists of the corpus in dir.
func LoadCoverage(dir string) (*Coverage, error) {
	c := &Coverage{aims: map[string][]string{}, answered: map[string]bool{}}
	kinds := map[string]bool{}
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "operations.tsv"), 4, func(_ int, f []string) error {
		rng, err := ddlcorpus.ParseRange(f[2])
		if err != nil {
			return err
		}
		c.operations = append(c.operations, operation{f[0], fields(f[1]), rng})
		for _, k := range fields(f[1]) {
			kinds[k] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = ddlcorpus.ReadTSV(filepath.Join(dir, "inventory.tsv"), 5, func(line int, f []string) error {
		rng, err := ddlcorpus.ParseRange(f[3])
		if err != nil {
			return err
		}
		if class, _, _ := strings.Cut(f[1], ":"); !slices.Contains([]string{"ddl", "query", "syntax", "other", "out"}, class) {
			return fmt.Errorf("no class is %q", f[1])
		}
		for _, k := range fields(f[2]) {
			if !kinds[k] && f[1] == "ddl" {
				return fmt.Errorf("no operation takes the kind %q", k)
			}
		}
		c.inventory = append(c.inventory, codeRow{line, fields(f[0]), f[1], fields(f[2]), rng, f[4]})
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = ddlcorpus.ReadTSV(filepath.Join(dir, "waivers.tsv"), 5, func(line int, f []string) error {
		rng, err := ddlcorpus.ParseRange(f[2])
		if err != nil {
			return err
		}
		if _, ok := pairWaiverClasses[f[3]]; !ok {
			return fmt.Errorf("class %q is none of the corpus's", f[3])
		}
		if f[4] == "" && f[3] != "gap" {
			return fmt.Errorf("say why")
		}
		c.waivers = append(c.waivers, pairWaiver{line, f[0], fields(f[1]), rng, f[3], f[4]})
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = ddlcorpus.ReadTSV(filepath.Join(dir, "aims.tsv"), 2, func(_ int, f []string) error {
		if c.aims[f[0]] != nil {
			return fmt.Errorf("%s has two rows", f[0])
		}
		c.aims[f[0]] = fields(f[1])
		return nil
	})
	return c, err
}

// A PairKey is an operation and a code.
type PairKey struct{ Operation, Code string }

// A Settled is what became of a pair on a release.
type Settled struct {
	How    string // "reached", "tried", "waived" or "open"
	Case   string // a case that reached it, or that tried the element
	States []string
	Note   string
}

// sharedOperation holds the codes of the query class, which any operation
// reaches for all.
const sharedOperation = "(any expression)"

// expected reports whether the lists expect a pair, on any release.
func (c *Coverage) expected(k PairKey) bool {
	i := slices.IndexFunc(c.operations, func(op operation) bool { return op.name == k.Operation })
	return slices.ContainsFunc(c.inventory, func(r codeRow) bool {
		if !slices.Contains(r.codes, k.Code) {
			return false
		}
		if r.class == "query" {
			return k.Operation == sharedOperation
		}
		return r.class == "ddl" && i >= 0 && slices.ContainsFunc(r.takes, func(kind string) bool { return slices.Contains(c.operations[i].takes, kind) })
	})
}

// Settle settles a release's pairs by the answers of its targets to the cases
// of corpus.
func (c *Coverage) Settle(corpus *Corpus, release ddlcorpus.Version, cases map[string][]ddlcorpus.Generated, ans *ddlcorpus.Answers) (map[PairKey]*Settled, []string) {
	var problems []string
	classOf := map[string]map[string]bool{}
	out := map[PairKey]*Settled{}
	ops := map[string]operation{}
	for _, op := range c.operations {
		if op.releases.Has(release) {
			ops[op.name] = op
		}
	}
	for _, r := range c.inventory {
		if !r.releases.Has(release) {
			continue
		}
		for _, code := range r.codes {
			if classOf[code] == nil {
				classOf[code] = map[string]bool{}
			}
			class, _, _ := strings.Cut(r.class, ":")
			classOf[code][class] = true
			switch class {
			case "query":
				out[PairKey{sharedOperation, code}] = &Settled{How: "open", Note: r.note}
			case "ddl":
				for _, op := range ops {
					if slices.ContainsFunc(r.takes, func(k string) bool { return slices.Contains(op.takes, k) }) {
						out[PairKey{op.name, code}] = &Settled{How: "open", Note: r.note}
					}
				}
			}
		}
	}

	type raised struct {
		id     string
		states map[string]bool
	}
	reached := map[PairKey]*raised{}
	answered := map[string]map[string]string{}  // element -> operation -> a case
	raisers := map[string]map[string][]string{} // code -> element -> operations
	aimed := map[PairKey]string{}               // -> a case written to reach it
	for _, target := range slices.Sorted(maps.Keys(cases)) {
		for _, g := range cases[target] {
			if _, ok := ops[g.Op]; !ok {
				problems = append(problems, fmt.Sprintf("%s: %s: operations.tsv has no %q", target, g.ID, g.Op))
				continue
			}
			text, ok := ans.Answer(g.ID, target)
			if !ok {
				continue
			}
			for _, code := range c.aims[g.ID] {
				k := PairKey{g.Op, code}
				if classOf[code]["query"] {
					k.Operation = sharedOperation
				}
				aimed[k] = g.ID
				if out[k] == nil && !c.expected(k) {
					problems = append(problems, fmt.Sprintf("aims.tsv: %s: the lists do not expect %s of %s", g.ID, code, g.Op))
				}
			}
			c.answered[g.ID] = true
			els := corpus.elementsOf(g)
			for _, el := range els {
				if answered[el] == nil {
					answered[el] = map[string]string{}
				}
				if answered[el][g.Op] == "" {
					answered[el][g.Op] = g.ID
				}
			}
			for _, e := range errorsOf(text) {
				k := PairKey{g.Op, e.code}
				if classOf[e.code]["query"] {
					k.Operation = sharedOperation
				}
				r := reached[k]
				if r == nil {
					r = &raised{id: g.ID, states: map[string]bool{}}
					reached[k] = r
				}
				r.states[e.state] = true
				if len(els) > 0 && raisers[e.code] == nil {
					raisers[e.code] = map[string][]string{}
				}
				for _, el := range els {
					raisers[e.code][el] = append(raisers[e.code][el], g.Op)
				}
			}
		}
	}
	for k, r := range reached {
		classes := classOf[k.Code]
		switch {
		case classes == nil:
			problems = append(problems, fmt.Sprintf("inventory.tsv holds no %s, which %s answers (%s)", k.Code, r.id, k.Operation))
		case !classes["ddl"] && !classes["query"] && !classes["syntax"]:
			problems = append(problems, fmt.Sprintf("inventory.tsv puts %s out of scope, and %s answers it (%s)", k.Code, r.id, k.Operation))
		case out[k] == nil && !classes["syntax"]:
			problems = append(problems, fmt.Sprintf("%s: %s answers %s, which the lists do not expect of it", k.Operation, r.id, k.Code))
		}
		if out[k] != nil {
			out[k].How, out[k].Case, out[k].States = "reached", r.id, slices.Sorted(maps.Keys(r.states))
		}
	}
	for k, s := range out {
		if s.How != "open" {
			continue
		}
		if id := aimed[k]; id != "" {
			s.How, s.Case = "tried", id
			continue
		}
		for _, el := range slices.Sorted(maps.Keys(raisers[k.Code])) {
			if id := answered[el][k.Operation]; id != "" {
				s.How, s.Case = "tried", id
				break
			}
		}
	}
	for _, w := range c.waivers {
		if !w.releases.Has(release) {
			continue
		}
		for _, code := range w.codes {
			took := false
			for k, s := range out {
				if k.Code != code || w.operation != "*" && w.operation != k.Operation {
					continue
				}
				switch {
				case s.How == "open" || s.How == "waived":
					s.How, s.Note, took = "waived", w.class+": "+w.note, true
				case s.How == "reached" && w.operation != "*":
					problems = append(problems, fmt.Sprintf("waivers.tsv:%d: %s reaches %s in %s", w.line, s.Case, code, k.Operation))
				}
			}
			if !took {
				problems = append(problems, fmt.Sprintf("waivers.tsv:%d: %s %s waives no open pair", w.line, w.operation, code))
			}
		}
	}
	slices.Sort(problems)
	return out, slices.Compact(problems)
}

// Unanswered are the cases of aims.tsv that no release settled answered.
func (c *Coverage) Unanswered() []string {
	var out []string
	for id := range c.aims {
		if !c.answered[id] {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// PairsText writes settled pairs, a row each.
func PairsText(pairs map[PairKey]*Settled) string {
	keys := slices.SortedFunc(maps.Keys(pairs), func(a, b PairKey) int {
		x, _ := strconv.Atoi(a.Code)
		y, _ := strconv.Atoi(b.Code)
		return cmp.Or(cmp.Compare(a.Operation, b.Operation), cmp.Compare(x, y))
	})
	var b strings.Builder
	for _, k := range keys {
		s := pairs[k]
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n", k.Operation, k.Code, strings.Join(s.States, " "), s.How, s.Case, s.Note)
	}
	return b.String()
}

// elementOf names the piece a mutation wrote, the same in every operation:
// column:fk.missing, kind=view, missing; "" for a case as written and for the
// same statement run another way.
func elementOf(g ddlcorpus.Generated) string {
	if !g.Mutation || g.Mode != "" {
		return ""
	}
	_, m, _ := strings.Cut(g.ID, "/")
	what, on, _ := strings.Cut(m, ":")
	what = strings.TrimRight(what, "0123456789")
	if slices.Contains(valueKinds, what) {
		return what + ":" + on
	}
	if marker, to, ok := strings.Cut(on, "="); ok && what == "kind" {
		return what + "=" + to + partOf(marker)
	}
	return what + partOf(on)
}

// partOf tells a marker of a part of an object from one of an object.
func partOf(marker string) string {
	if strings.Count(marker, ".") > 1 {
		return " part"
	}
	return ""
}

type answeredError struct{ code, state string }

// errorsOf reads every error of an answer, each with its state.
func errorsOf(text string) []answeredError {
	var out []answeredError
	for _, l := range strings.Split(text, "\n") {
		if code, ok := strings.CutPrefix(l, "result: ERROR "); ok {
			out = append(out, answeredError{code: code})
		} else if code, ok := strings.CutPrefix(l, "then: ERROR "); ok {
			out = append(out, answeredError{code: code})
		} else if st, ok := strings.CutPrefix(strings.TrimSpace(l), "state: "); ok && len(out) > 0 && out[len(out)-1].state == "" {
			out[len(out)-1].state = st
		} else if strings.HasPrefix(l, "changes: ") {
			break
		}
	}
	return out
}
