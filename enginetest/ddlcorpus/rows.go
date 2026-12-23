package ddlcorpus

import (
	"fmt"
	"sort"
	"strings"
)

// A Snapshot is what a readout read: each relation's rows, by key.
type Snapshot struct {
	Rows map[string]map[string]*Row // relation -> key -> row
}

// A Row is one row a readout read.
type Row struct {
	Name string            // how a header names it
	Cols map[string]string // the columns it shows
	// Facts are values no answer shows, whose change is a fact about the
	// statement, keyed by the fact: a table's id changing means it was
	// rebuilt ("rebuilt: a new table id").
	Facts map[string]string
}

// NewSnapshot is an empty snapshot.
func NewSnapshot() *Snapshot { return &Snapshot{Rows: map[string]map[string]*Row{}} }

// Add adds a row; it fails when the relation already holds the key.
func (s *Snapshot) Add(relation, key string, r *Row) error {
	rows := s.Rows[relation]
	if rows == nil {
		rows = map[string]*Row{}
		s.Rows[relation] = rows
	}
	if _, ok := rows[key]; ok {
		return fmt.Errorf("%s holds two rows keyed %q", relation, key)
	}
	rows[key] = r
	return nil
}

// Null is how a row writes SQL NULL.
const Null = "∅"

const valueIndent = "        "

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Delta renders the rows that differ between two snapshots: "+" a row
// after has and before lacks, "-" the reverse, "~" a row whose columns
// changed, with each change, and each fact its fact columns state. It fails
// when two rows read alike, since a header must name one row.
func Delta(before, after *Snapshot) ([]string, error) { return delta(before, after, true) }

// Differences is Delta less the facts: what differs between two snapshots
// that should hold the same schema, such as two builds of one fixture,
// whose tables' ids differ.
func Differences(before, after *Snapshot) ([]string, error) { return delta(before, after, false) }

func delta(before, after *Snapshot, facts bool) ([]string, error) {
	var out []string
	headers := map[string]bool{}
	relations := map[string]bool{}
	for r := range before.Rows {
		relations[r] = true
	}
	for r := range after.Rows {
		relations[r] = true
	}
	for _, rel := range sortedKeys(relations) {
		b, a := before.Rows[rel], after.Rows[rel]
		var entries []string
		add := func(header, body string) error {
			if headers[header] {
				return fmt.Errorf("two rows read alike: %q; its name leaves out a key column", header)
			}
			headers[header] = true
			entries = append(entries, header+"\n"+body)
			return nil
		}
		for k, ar := range a {
			br, ok := b[k]
			if !ok {
				if err := add(fmt.Sprintf("+ %s  %s", rel, ar.Name), columnsText(ar)); err != nil {
					return nil, err
				}
				continue
			}
			var changed []string
			for _, col := range sortedKeys(union(br.Cols, ar.Cols)) {
				bv, bok := br.Cols[col]
				av, aok := ar.Cols[col]
				switch {
				case bok && aok && bv != av:
					changed = append(changed, fmt.Sprintf("      %s: %s → %s\n", col, IndentLines(bv, valueIndent), IndentLines(av, valueIndent)))
				case bok && !aok:
					changed = append(changed, fmt.Sprintf("      %s: %s → (no column)\n", col, IndentLines(bv, valueIndent)))
				case !bok && aok:
					changed = append(changed, fmt.Sprintf("      %s: (no column) → %s\n", col, IndentLines(av, valueIndent)))
				}
			}
			for _, fact := range sortedKeys(ar.Facts) {
				if !facts {
					break
				}
				if br.Facts[fact] != ar.Facts[fact] {
					changed = append(changed, fmt.Sprintf("      %s\n", fact))
				}
			}
			if len(changed) > 0 {
				sort.Strings(changed)
				if err := add(fmt.Sprintf("~ %s  %s", rel, br.Name), strings.Join(changed, "")); err != nil {
					return nil, err
				}
			}
		}
		for k, br := range b {
			if _, ok := a[k]; !ok {
				if err := add(fmt.Sprintf("- %s  %s", rel, br.Name), ""); err != nil {
					return nil, err
				}
			}
		}
		sort.Strings(entries)
		out = append(out, entries...)
	}
	return out, nil
}

func union(a, b map[string]string) map[string]bool {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	return m
}

func columnsText(r *Row) string {
	var s strings.Builder
	for _, col := range sortedKeys(r.Cols) {
		fmt.Fprintf(&s, "      %s = %s\n", col, IndentLines(r.Cols[col], valueIndent))
	}
	return s.String()
}

// Baseline renders every row of a snapshot, as a target's baseline file
// holds it.
func Baseline(s *Snapshot) (string, error) {
	var b strings.Builder
	headers := map[string]bool{}
	for _, rel := range sortedKeys(s.Rows) {
		var entries []string
		for _, r := range s.Rows[rel] {
			header := fmt.Sprintf("%s  %s", rel, r.Name)
			if headers[header] {
				return "", fmt.Errorf("two rows of the baseline read alike: %q; its name leaves out a key column", header)
			}
			headers[header] = true
			entries = append(entries, header+"\n"+columnsText(r))
		}
		sort.Strings(entries)
		for _, e := range entries {
			b.WriteString(e)
		}
	}
	return b.String(), nil
}
