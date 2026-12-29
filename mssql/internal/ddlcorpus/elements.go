package ddlcorpus

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// valueKinds are the kinds of value a template may mark, and an element of
// elements.tsv may stand for: what follows a column's name, a type, a table's
// key, foreign key or check constraint, an index option, a default's
// expression and a constraint's name.
var valueKinds = []string{"column", "type", "key", "fk", "check", "option", "default", "name"}

// An element is a row of elements.tsv: a piece of a statement, most of which
// break one rule.
type element struct {
	kind     string
	id       string
	releases ddlcorpus.Range
	text     string
}

func loadElements(dir string) ([]element, error) {
	var out []element
	seen := map[string]bool{}
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "elements.tsv"), 4, func(line int, c []string) error {
		rng, err := ddlcorpus.ParseRange(c[2])
		if err != nil {
			return fmt.Errorf("elements.tsv:%d: %v", line, err)
		}
		if !slices.Contains(valueKinds, c[0]) {
			return fmt.Errorf("elements.tsv:%d: no value is of the kind %q", line, c[0])
		}
		id := c[0] + ":" + c[1]
		if seen[id] {
			return fmt.Errorf("elements.tsv:%d: two elements are named %s", line, id)
		}
		seen[id] = true
		out = append(out, element{kind: c[0], id: c[1], releases: rng, text: c[3]})
		return nil
	})
	return out, err
}

// transplants write each element into a success case in place of a value of
// its kind, one at a time. The server says what each does there: a check one
// operation makes of a piece, another may not. Such a mutation is named after
// its element, with a number after the kind for a case's second value of one,
// so that the same element is told across operations.
func transplants(d *ddlcorpus.Dialect, elements []element, s *ddlcorpus.Subject) ([]ddlcorpus.Generated, error) {
	if !s.Mutable() {
		return nil, nil
	}
	var out []ddlcorpus.Generated
	count := map[string]int{}
	for i, tok := range s.Template.Toks {
		if tok.Kind != ddlcorpus.Value {
			continue
		}
		count[tok.Path]++
		marker := tok.Path
		if n := count[tok.Path]; n > 1 {
			marker = fmt.Sprintf("%s%d", tok.Path, n)
		}
		for _, el := range elements {
			if el.kind != tok.Path || !el.releases.Has(s.Target.Release) {
				continue
			}
			id := marker + ":" + el.id
			text, err := ddlcorpus.ParseTemplate(el.text, nil, d.Values).Write(s.Objects, ddlcorpus.Rendering{})
			if err != nil {
				return nil, fmt.Errorf("element %s:%s: %w", el.kind, el.id, err)
			}
			stmt, err := s.Template.Write(s.Objects, ddlcorpus.Rendering{}.With(fmt.Sprintf("value:%d", i), text))
			if err != nil {
				return nil, fmt.Errorf("mutation %s: %w", id, err)
			}
			out = append(out, s.Mutation(id, stmt))
		}
	}
	return out, nil
}

// elementsWritten holds the elements each statement was written with. The
// generator drops a transplant that writes what a case already does, and the
// case then answers for the element.
type elementsWritten struct {
	mu sync.Mutex
	of map[string][]string // an operation's setup and statement -> elements
}

func (w *elementsWritten) add(gs []ddlcorpus.Generated) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, g := range gs {
		k, el := statementKey(g), elementOf(g)
		if !slices.Contains(w.of[k], el) {
			w.of[k] = append(w.of[k], el)
		}
	}
}

func statementKey(g ddlcorpus.Generated) string {
	return g.Op + "\x00" + strings.Join(g.Setup, "\x00") + "\x01" + g.Statement
}

// elementsOf are the elements a case's statement holds.
func (c *Corpus) elementsOf(g ddlcorpus.Generated) []string {
	if g.Mode != "" {
		return nil
	}
	c.written.mu.Lock()
	defer c.written.mu.Unlock()
	out := slices.Clone(c.written.of[statementKey(g)])
	if el := elementOf(g); el != "" && !slices.Contains(out, el) {
		out = append(out, el)
	}
	return out
}
