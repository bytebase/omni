package ddlcorpus

import (
	"cmp"
	"fmt"
	"slices"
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

const (
	columnIndent = "      "   // before a column of a row
	valueIndent  = "        " // before the other lines of its value
)

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// A Change is one row that differs between two snapshots.
type Change struct {
	Mark     string // "+" a row that came, "-" one that went, "~" one changed in place
	Relation string
	Name     string
	// Old and New are its columns: New alone holds every column of a row that
	// came, and both hold the columns that changed of a row changed in place,
	// NoColumn where one side lacks it. A row that went has none, since an
	// answer does not write them.
	Old, New map[string]string
	Facts    []string // what a row changed in place says besides (Row.Facts)
	// Rebuilt is a row changed in place that a side made again under its
	// name: one that went and one that came, whose old values the answer
	// does not write.
	Rebuilt bool
}

// NoColumn is the value of a column a row lacks, on a change of the row that
// gave it or took it.
const NoColumn = "(no column)"

// arrow separates a column's old value from its new one.
const arrow = " → "

func (c *Change) header() string { return c.Mark + " " + c.Relation + "  " + c.Name }

// ChangesBetween lists the rows that differ between two snapshots, by
// relation, name and mark. Its maps may be the snapshots' own.
func ChangesBetween(before, after *Snapshot) []Change {
	var out []Change
	for rel, a := range after.Rows {
		b := before.Rows[rel]
		for k, ar := range a {
			br, ok := b[k]
			if !ok {
				out = append(out, Change{Mark: "+", Relation: rel, Name: ar.Name, New: ar.Cols})
				continue
			}
			c := Change{Mark: "~", Relation: rel, Name: br.Name}
			note := func(col, bv, av string) {
				if c.Old == nil {
					c.Old, c.New = map[string]string{}, map[string]string{}
				}
				c.Old[col], c.New[col] = bv, av
			}
			for col, bv := range br.Cols {
				if av, ok := ar.Cols[col]; !ok {
					note(col, bv, NoColumn)
				} else if av != bv {
					note(col, bv, av)
				}
			}
			for col, av := range ar.Cols {
				if _, ok := br.Cols[col]; !ok {
					note(col, NoColumn, av)
				}
			}
			for fact, v := range ar.Facts {
				if br.Facts[fact] != v {
					c.Facts = append(c.Facts, fact)
				}
			}
			if c.Old != nil || c.Facts != nil {
				sort.Strings(c.Facts)
				out = append(out, c)
			}
		}
	}
	for rel, b := range before.Rows {
		for k, br := range b {
			if _, ok := after.Rows[rel][k]; !ok {
				out = append(out, Change{Mark: "-", Relation: rel, Name: br.Name})
			}
		}
	}
	slices.SortFunc(out, func(a, b Change) int {
		return cmp.Or(cmp.Compare(a.Relation, b.Relation), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Mark, b.Mark))
	})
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
	entries := map[string][]string{} // by relation
	headers := map[string]bool{}
	for _, c := range ChangesBetween(before, after) {
		var body string
		switch c.Mark {
		case "+":
			body = columnsText(c.New)
		case "~":
			var changed []string
			for col, v := range c.New {
				changed = append(changed, fmt.Sprintf("%s%s: %s%s%s\n", columnIndent, col, IndentLines(c.Old[col], valueIndent), arrow, IndentLines(v, valueIndent)))
			}
			if facts {
				for _, fact := range c.Facts {
					changed = append(changed, columnIndent+fact+"\n")
				}
			}
			if len(changed) == 0 {
				continue
			}
			sort.Strings(changed)
			body = strings.Join(changed, "")
		}
		header := c.header()
		if headers[header] {
			return nil, fmt.Errorf("two rows read alike: %q; its name leaves out a key column", header)
		}
		headers[header] = true
		entries[c.Relation] = append(entries[c.Relation], header+"\n"+body)
	}
	var out []string
	for _, rel := range sortedKeys(entries) {
		sort.Strings(entries[rel])
		out = append(out, entries[rel]...)
	}
	return out, nil
}

// ReadChanges reads the rows an answer's text says the statement changed, or
// a setup's says it did, back from what Delta wrote. A mark the engine's own
// readout adds to Delta's stays as it is.
func ReadChanges(text string) []Change {
	const head = "changes: "
	at := 0
	if !strings.HasPrefix(text, head) {
		if at = strings.Index(text, "\n"+head) + 1; at == 0 {
			return nil
		}
	}
	_, rows, _ := strings.Cut(text[at:], "\n")
	var out []Change
	for _, r := range readRows(strings.Split(rows, "\n"), true) {
		c := Change{Mark: r.mark}
		c.Relation, c.Name, _ = strings.Cut(r.header, "  ")
		if len(r.cols) > 0 {
			c.New = map[string]string{}
		}
		for _, col := range r.cols {
			if c.Mark == "+" {
				c.New[col.name] = col.value
				continue
			}
			older, newer, ok := cutArrow(col.value)
			if !ok {
				c.Facts = append(c.Facts, col.line)
				continue
			}
			if c.Old == nil {
				c.Old = map[string]string{}
			}
			c.Old[col.name], c.New[col.name] = older, newer
		}
		out = append(out, c)
	}
	return out
}

// ReadBaseline reads the rows Baseline wrote, each as a row that came.
func ReadBaseline(text string) []Change {
	var out []Change
	for _, r := range readRows(strings.Split(text, "\n"), false) {
		c := Change{Mark: "+", New: map[string]string{}}
		c.Relation, c.Name, _ = strings.Cut(r.header, "  ")
		for _, col := range r.cols {
			c.New[col.name] = col.value
		}
		out = append(out, c)
	}
	return out
}

// cutArrow splits a change of a column into its old and new values. A value
// may hold an arrow of its own (a comment does), and then both usually do:
// the one in the middle is the change's.
func cutArrow(s string) (older, newer string, ok bool) {
	parts := strings.Split(s, arrow)
	if len(parts) == 1 {
		return "", "", false
	}
	mid := len(parts) / 2
	return strings.Join(parts[:mid], arrow), strings.Join(parts[mid:], arrow), true
}

// A textRow is a row as Delta or Baseline writes it: its mark ("" in a
// baseline), its header after the mark, and its columns' lines.
type textRow struct {
	mark, header string
	cols         []textCol
}

// A textCol is a column's lines: the first as written, and the name and
// value cut from it, with the value's other lines less their indent.
type textCol struct{ line, name, value string }

// readRows reads the rows of an answer's changes (marked) or of a baseline.
func readRows(lines []string, marked bool) []textRow {
	var rows []textRow
	var row *textRow // the last of rows
	for _, line := range lines {
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, valueIndent) && row != nil && len(row.cols) > 0:
			row.cols[len(row.cols)-1].value += "\n" + line[len(valueIndent):]
		case strings.HasPrefix(line, columnIndent) && row != nil:
			c := textCol{line: line[len(columnIndent):]}
			c.name, c.value = cutColumn(c.line, row.mark)
			row.cols = append(row.cols, c)
		default:
			r := textRow{header: line}
			if marked {
				r.mark, r.header, _ = strings.Cut(line, " ")
			}
			rows = append(rows, r)
			row = &rows[len(rows)-1]
		}
	}
	return rows
}

// cutColumn splits a column line of a row: "col = value" in an added row or
// a baseline, "col: old → new" in a changed one, and a bare flag such as
// "rewritten".
func cutColumn(line, mark string) (string, string) {
	sep := ": "
	if mark == "+" || mark == "" {
		sep = " = "
	}
	if col, val, ok := strings.Cut(line, sep); ok {
		return col, val
	}
	return line, ""
}

func columnsText(cols map[string]string) string {
	var s strings.Builder
	for _, col := range sortedKeys(cols) {
		fmt.Fprintf(&s, "%s%s = %s\n", columnIndent, col, IndentLines(cols[col], valueIndent))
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
			entries = append(entries, header+"\n"+columnsText(r.Cols))
		}
		sort.Strings(entries)
		for _, e := range entries {
			b.WriteString(e)
		}
	}
	return b.String(), nil
}
