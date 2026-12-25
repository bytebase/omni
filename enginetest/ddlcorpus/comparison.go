package ddlcorpus

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A Comparison says which of the rows a statement changes an engine and
// omni's catalog are compared in, and in which form. What it leaves out, it
// leaves out of both sides.
type Comparison struct {
	// Relations are the relations compared, each with the columns compared.
	// A relation with no columns is compared by the rows that come and go
	// alone. One with columns is compared by their values too: every column
	// of a row that comes, and the new values of the columns that change of a
	// row changed in place. Of a value of several lines, such as a SHOW
	// CREATE text, the lines that come and go are compared, so that a line
	// the two sides already wrote otherwise does not show in every case.
	Relations map[string][]string
	// Rewrite writes a row of either side in the form the two are compared
	// in, with all the columns it has, and reports whether it is compared at
	// all; nil for as it is. Rows of a side it gives one name become one.
	// Equivalences.Rewritten helps it where the catalog writes one release's
	// text and the target is an older one.
	Rewrite func(t Target, c *Change) bool
	// Refusals compares a case that both refuse too, where a refused
	// statement can leave a change behind.
	Refusals bool
	// Fixture compares the fixture, and what each setup changes, too. Their
	// differences are listed once, under "(baseline)" and under the setup.
	Fixture bool
	// Unjudged lists a case whose changed rows are all left out as one that
	// was not judged, with their relations, where omni changed nothing
	// compared either; off, such a case counts as changing the same rows.
	Unjudged bool
	// AddedOnly compares, of the rows a statement changes, those that come
	// and go alone: a row changed in place, or made again under its name, is
	// left out of both sides.
	AddedOnly bool
	// SkipRebuilt leaves out of both sides a row either side made again
	// under its name: its new values cannot be held to the other side's
	// changes, which a row kept in place lists alone.
	SkipRebuilt bool
}

// compares reports whether what a case changed is compared, given what it
// did on the engine and in omni.
func (p *Comparison) compares(v verdict) bool {
	return v.engine == verdictOK && v.omni == verdictOK || p.Refusals && refuses(v.engine) && refuses(v.omni)
}

// differences is where what a case changed on the engine and in omni
// differs, a line each, which starts with the side that holds it.
func (p *Comparison) differences(t Target, side string, engine, omni []Change) []string {
	a, leftOut := p.stated(t, engine)
	b, _ := p.stated(t, omni)
	if p.Unjudged && len(a) == 0 && len(b) == 0 && len(leftOut) > 0 {
		return []string{unjudged + " " + strings.Join(leftOut, ", ")}
	}
	n := map[string]int{}
	add := func(side, line string) { n[side+" "+oneLine.Replace(line)]++ }
	for h := range unionOf(a, b) {
		ca, cb := a[h], b[h]
		if p.SkipRebuilt && (ca != nil && ca.Rebuilt || cb != nil && cb.Rebuilt) {
			continue
		}
		switch {
		case !strings.HasPrefix(h, "~") && cb == nil:
			add(side, h)
		case !strings.HasPrefix(h, "~") && ca == nil:
			add(omniSide, h)
		default:
			onlyA, onlyB := valueDifferences(ca, cb)
			for _, l := range onlyA {
				add(side, h+"  "+l)
			}
			for _, l := range onlyB {
				add(omniSide, h+"  "+l)
			}
		}
	}
	var out []string
	for l, times := range n {
		if times > 1 {
			l += fmt.Sprintf(" ×%d", times)
		}
		out = append(out, l)
	}
	slices.Sort(out)
	return out
}

// oneLine writes what a row of a table cannot hold.
var oneLine = strings.NewReplacer("\t", `\t`, "\n", `\n`)

// stated is the part of a side's changes that is compared, by header, each
// with the columns compared alone; and the relations of the rows left out.
func (p *Comparison) stated(t Target, changes []Change) (map[string]*Change, []string) {
	rows := map[string]*Change{}
	var leftOut []string
	for _, c := range changes {
		cols, ok := p.Relations[c.Relation]
		rel := c.Relation
		if ok && p.Rewrite != nil {
			// The maps may be a snapshot's own.
			c.Old, c.New = maps.Clone(c.Old), maps.Clone(c.New)
			ok = p.Rewrite(t, &c)
		}
		if ok {
			ok = c.keep(cols)
		}
		if !ok {
			leftOut = append(leftOut, rel)
			continue
		}
		rows[c.header()] = &c
	}
	// A row that came and one that went under one name are an object made
	// again, which is there before and after: a row changed in place, whose
	// old values the answer does not write.
	for h, came := range rows {
		went := "-" + h[1:]
		if h[0] != '+' || rows[went] == nil {
			continue
		}
		delete(rows, h)
		delete(rows, went)
		if len(came.New) > 0 || p.SkipRebuilt {
			rows["~"+h[1:]] = &Change{Mark: "~", Relation: came.Relation, Name: came.Name, New: came.New, Rebuilt: true}
		}
	}
	if p.AddedOnly {
		for h := range rows {
			if h[0] == '~' {
				delete(rows, h)
			}
		}
	}
	slices.Sort(leftOut)
	return rows, slices.Compact(leftOut)
}

// keep keeps the columns named of a change, and of a row changed in place
// those whose values still differ. It reports whether the change says
// anything still.
func (c *Change) keep(cols []string) bool {
	switch c.Mark {
	case "+", "-", "~":
	default:
		return false // a mark of the engine's own readout
	}
	older, newer := map[string]string{}, map[string]string{}
	for _, col := range cols {
		v, ok := c.New[col]
		if !ok || c.Mark == "~" && c.Old[col] == v {
			continue
		}
		newer[col] = v
		if o, ok := c.Old[col]; ok {
			older[col] = o
		}
	}
	c.Old, c.New, c.Facts = older, newer, nil
	return c.Mark != "~" || len(newer) > 0
}

// valueDifferences is where the values of one row differ on two sides, each
// nil for a side that did not change the row: "column = value", or for a
// text its lines, "column + line" for one that came, "column - line" for one
// that went and "column ~ line" for one that stands elsewhere.
func valueDifferences(a, b *Change) (onlyA, onlyB []string) {
	if a == nil {
		a = &Change{}
	}
	if b == nil {
		b = &Change{}
	}
	for col := range unionOf(a.New, b.New) {
		va, inA := a.New[col]
		vb, inB := b.New[col]
		if inA && inB && va == vb {
			continue
		}
		if strings.Contains(va+vb+a.Old[col]+b.Old[col], "\n") {
			la, lb := textDifferences(a.Old[col], va, b.Old[col], vb, inA && inB)
			for _, l := range la {
				onlyA = append(onlyA, col+" "+l)
			}
			for _, l := range lb {
				onlyB = append(onlyB, col+" "+l)
			}
			continue
		}
		if inA {
			onlyA = append(onlyA, col+" = "+va)
		}
		if inB {
			onlyB = append(onlyB, col+" = "+vb)
		}
	}
	return onlyA, onlyB
}

// textDifferences is where two changes of a text differ, a0 to a1 and b0 to
// b1: the lines that came or went on one side alone. When the same lines
// came and went and both sides changed the text, a line may still have come
// at another place: it is one the two new texts hold at two places and the
// two old ones did not. Among lines the two sides already wrote otherwise,
// places cannot be told apart.
func textDifferences(a0, a1, b0, b1 string, both bool) (onlyA, onlyB []string) {
	oldA, newA, oldB, newB := textLines(a0), textLines(a1), textLines(b0), textLines(b1)
	onlyA, onlyB = without(lineEdits(oldA, newA), lineEdits(oldB, newB)), without(lineEdits(oldB, newB), lineEdits(oldA, newA))
	if !both || len(onlyA)+len(onlyB) > 0 {
		return onlyA, onlyB
	}
	if a0 == b0 {
		newA, newB = strings.Split(a1, "\n"), strings.Split(b1, "\n")
	}
	for _, e := range without(lineEdits(newA, newB), lineEdits(oldA, oldB)) {
		if e[0] == '-' {
			onlyA = append(onlyA, "~"+e[1:])
		} else {
			onlyB = append(onlyB, "~"+e[1:])
		}
	}
	return onlyA, onlyB
}

// textLines are a text's lines, less the comma after an item of a list: a
// line gets one when another item comes after it.
func textLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, ",")
	}
	return lines
}

// lineEdits are the fewest lines to take out of a and to put in to make b,
// "- line" and "+ line".
func lineEdits(a, b []string) []string {
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	// common[i][j] is the length of the longest common subsequence of a[i:]
	// and b[j:].
	common := make([][]int, len(a)+1)
	for i := range common {
		common[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			i, j = i+1, j+1
		case j == len(b) || i < len(a) && common[i+1][j] >= common[i][j+1]:
			out = append(out, "- "+a[i])
			i++
		default:
			out = append(out, "+ "+b[j])
			j++
		}
	}
	return out
}

// without is a less b, each string as often as a holds it more.
func without(a, b []string) []string {
	n := map[string]int{}
	for _, x := range b {
		n[x]++
	}
	var out []string
	for _, x := range a {
		if n[x] > 0 {
			n[x]--
			continue
		}
		out = append(out, x)
	}
	return out
}

func unionOf[V any](a, b map[string]V) map[string]bool {
	m := make(map[string]bool, len(a)+len(b))
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	return m
}

// Rewritten is a value of a relation's column, or a row's name for the
// column "", that a release wrote, as the corpus's newest release writes it:
// each row of rewrites.tsv of a later release, applied in turn. A pattern
// meets the lines of a value with their indentation, which Classify takes
// off all but the first.
func (eq *Equivalences) Rewritten(from Version, relation, column, value string) string {
	rows := eq.renames[relation]
	if column != "" {
		rows = eq.rewrites[relation+"."+column]
	}
	for _, r := range rows {
		if from.Compare(r.From) < 0 {
			value = r.Pattern.ReplaceAllString(value, r.Replace)
		}
	}
	return value
}
