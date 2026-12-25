package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Answers is the committed answers: each case's answer on each target, and
// what each family's setups changed.
//
// A corpus directory holds them as answers/<family>.txt, a case as
// "== <id>" and its answers under "-- <target> <target>..." lines that group
// the targets that answered alike; setups/<family>.txt, each setup once
// under "== setup" and its changes grouped the same way; and index.tsv, a
// row per case and a column per target, where equal letters mean equal
// answers, under a line for each target naming what it was recorded on.
type Answers struct {
	Targets []string // every target the index has a column for, in order
	Family  map[string]string
	Text    map[string]map[string]string            // id -> target -> answer text
	Setups  map[string]map[string]map[string]string // family -> setup key -> target -> text
	On      map[string]RecordedOn                   // target -> what its answers were recorded on
	By      string                                  // what records them, as the files' headers name it
	// Noun is what the files' headers call a target, "target" when empty:
	// PostgreSQL's corpus answers for releases.
	Noun string
	// Header is lines the index opens with, before the targets' recorded-on
	// lines: what a corpus that records every target on one fixture says of
	// the fixture. ReadAnswers leaves it to the corpus to read.
	Header string
	// Against names, for a target that answers part of the cases, the one it
	// is held to, a target that answers them all: it keeps the answers that
	// differ from the other's. Same are the cases it ran and answered as the
	// other did, by id and target, each "=" in the index, which tells them
	// from cases it never ran. Classify reads the answers a target holds, so
	// such a target has no place in its chain.
	Against map[string]string
	Same    map[string]map[string]bool
}

// Answer is a case's answer on a target: the one it holds, or the one it
// was held to and gave too, less the sites, which it may not name.
func (a *Answers) Answer(id, target string) (string, bool) {
	if a.Same[id][target] {
		text, ok := a.Text[id][a.Against[target]]
		return WithoutSite(text), ok
	}
	text, ok := a.Text[id][target]
	return text, ok
}

// setup is what a case's setup changed on a target, as the setup files hold
// it; false when the case has none.
func (a *Answers) setup(id, target string) (string, bool) {
	text, ok := a.Answer(id, target)
	if !ok {
		return "", false
	}
	if a.Same[id][target] {
		target = a.Against[target]
	}
	changes, ok := a.Setups[a.Family[id]][SetupKeyOf(text)][target]
	return changes, ok
}

func (a *Answers) noun() string {
	if a.Noun == "" {
		return "target"
	}
	return a.Noun
}

// RecordedOn is what a target's answers were recorded on: the hash of the
// fixture its release builds, and the readout's revision. Answers recorded
// on another are stale, and the target records again.
type RecordedOn struct {
	Fixture string
	Readout int
}

const recordedOnLine = "# %s recorded on fixture %s readout %d"

// sameCell is the index's cell of a case a target answered as the one it is
// held to.
const sameCell = "="

const setupHeader = "== setup\n"

func answersDir(dir string) string { return filepath.Join(dir, "answers") }
func setupsDir(dir string) string  { return filepath.Join(dir, "setups") }
func indexPath(dir string) string  { return filepath.Join(dir, "index.tsv") }

// NewAnswers is a corpus's answers before any is recorded.
func NewAnswers(targets []string, by string) *Answers {
	return &Answers{
		Targets: targets,
		Family:  map[string]string{},
		Text:    map[string]map[string]string{},
		Setups:  map[string]map[string]map[string]string{},
		On:      map[string]RecordedOn{},
		By:      by,
		Same:    map[string]map[string]bool{},
	}
}

// ReadAnswers reads a corpus's committed answers; a corpus that has none yet
// has empty answers.
func ReadAnswers(dir string, targets []string, by string) (*Answers, error) {
	a := NewAnswers(targets, by)
	b, err := os.ReadFile(indexPath(dir))
	if os.IsNotExist(err) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	var columns []string // the index's targets
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "#") {
			cells := strings.Split(line, "\t")
			if columns == nil {
				columns = cells
				continue
			}
			for i, c := range cells[1:] {
				if c == sameCell && i+1 < len(columns) {
					a.setSame(cells[0], columns[i+1])
				}
			}
			continue
		}
		if !strings.HasPrefix(line, "# ") || !strings.Contains(line, " recorded on ") {
			continue
		}
		var target string
		var on RecordedOn
		if _, err := fmt.Sscanf(line, recordedOnLine, &target, &on.Fixture, &on.Readout); err != nil {
			return nil, fmt.Errorf("%s: %q: %w", indexPath(dir), line, err)
		}
		a.On[target] = on
	}
	files, err := filepath.Glob(filepath.Join(answersDir(dir), "*.txt"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		fam := strings.TrimSuffix(filepath.Base(f), ".txt")
		if err := a.parse(fam, string(text)); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	files, err = filepath.Glob(filepath.Join(setupsDir(dir), "*.txt"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		fam := strings.TrimSuffix(filepath.Base(f), ".txt")
		if err := a.parseSetups(fam, string(text)); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	return a, nil
}

// groups reads a file of "== <name>" blocks, each holding texts under
// "-- <target>..." lines; name is "" for a block whose header is "== setup",
// whose name is the setup key that follows.
func groups(text string, block func(line int, name string) (map[string]string, error)) error {
	var cur map[string]string
	var targets []string
	var body strings.Builder
	flush := func() {
		for _, t := range targets {
			cur[t] = body.String()
		}
		targets = nil
		body.Reset()
	}
	lines := strings.SplitAfter(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case line == "" || line == "\n" || strings.HasPrefix(line, "#") && cur == nil:
		case strings.HasPrefix(line, "== "):
			flush()
			name := strings.TrimSuffix(strings.TrimPrefix(line, "== "), "\n")
			if line == setupHeader {
				var key strings.Builder
				for i+1 < len(lines) && !strings.HasPrefix(lines[i+1], "-- ") {
					i++
					key.WriteString(lines[i])
				}
				name = key.String()
			}
			var err error
			if cur, err = block(i+1, name); err != nil {
				return err
			}
		case strings.HasPrefix(line, "-- "):
			flush()
			if cur == nil {
				return fmt.Errorf("line %d: a target group outside a block", i+1)
			}
			targets = strings.Fields(strings.TrimPrefix(line, "-- "))
		default:
			if targets == nil {
				return fmt.Errorf("line %d: a line outside a target group", i+1)
			}
			body.WriteString(line)
		}
	}
	flush()
	return nil
}

func (a *Answers) parse(family, text string) error {
	return groups(text, func(line int, id string) (map[string]string, error) {
		if _, ok := a.Text[id]; ok {
			return nil, fmt.Errorf("line %d: case %s twice", line, id)
		}
		a.Text[id] = map[string]string{}
		a.Family[id] = family
		return a.Text[id], nil
	})
}

func (a *Answers) parseSetups(family, text string) error {
	bySetup := map[string]map[string]string{}
	a.Setups[family] = bySetup
	return groups(text, func(line int, key string) (map[string]string, error) {
		if _, ok := bySetup[key]; ok {
			return nil, fmt.Errorf("line %d: setup twice", line)
		}
		bySetup[key] = map[string]string{}
		return bySetup[key], nil
	})
}

// A Recorded case is one case's answer in a recording.
type Recorded struct {
	ID     string
	Family string
	Setup  []string
	Answer *Answer
}

// Merge replaces a target's answers with a recording's: the cases it ran
// get their new answers, and cases it no longer runs lose that target; so
// do the setups. It fails when one setup changed two cases' schemas
// otherwise, which rebuilding the fixture for each case should make
// impossible.
func (a *Answers) Merge(target string, cases []Recorded) error {
	return a.MergeSome(target, cases, nil)
}

// MergeSome is Merge of a recording of the cases asked names, nil for
// every case: every other case's answer on the target, and each setup
// another case still runs there, stay as they were.
func (a *Answers) MergeSome(target string, cases []Recorded, asked func(id string) bool) error {
	if asked == nil {
		asked = func(string) bool { return true }
	}
	// The targets held to this one are written out before its answers
	// change, and held to the new ones after: what each answered stays.
	for t, other := range a.Against {
		if other == target {
			a.unfold(t)
			defer a.fold(t)
		}
	}
	a.unfold(target)
	defer a.fold(target)
	kept := map[string]bool{} // family + setup key, which a case not asked for runs
	for id, byTarget := range a.Text {
		if text, ok := byTarget[target]; ok && !asked(id) {
			kept[a.Family[id]+"\x00"+SetupKeyOf(text)] = true
		}
	}
	for fam, bySetup := range a.Setups {
		for key, byTarget := range bySetup {
			if !kept[fam+"\x00"+key] {
				delete(byTarget, target)
			}
			if len(byTarget) == 0 {
				delete(bySetup, key)
			}
		}
		if len(bySetup) == 0 {
			delete(a.Setups, fam)
		}
	}
	ran := map[string]bool{}
	var conflicts []string
	for _, g := range cases {
		ran[g.ID] = true
		if a.Text[g.ID] == nil {
			a.Text[g.ID] = map[string]string{}
		}
		a.Family[g.ID] = g.Family
		a.Text[g.ID][target] = g.Answer.Text()
		if len(g.Setup) == 0 {
			continue
		}
		if a.Setups[g.Family] == nil {
			a.Setups[g.Family] = map[string]map[string]string{}
		}
		key := SetupKey(g.Setup)
		if a.Setups[g.Family][key] == nil {
			a.Setups[g.Family][key] = map[string]string{}
		}
		if prev, ok := a.Setups[g.Family][key][target]; ok && prev != g.Answer.SetupText() {
			conflicts = append(conflicts, fmt.Sprintf("%s: the setup of %s changed the schema otherwise than the same setup of another case:\n%s",
				target, g.ID, LineDiff(prev, g.Answer.SetupText())))
			continue
		}
		a.Setups[g.Family][key][target] = g.Answer.SetupText()
	}
	for id, byTarget := range a.Text {
		if !ran[id] && asked(id) {
			delete(byTarget, target)
		}
		if len(byTarget) == 0 {
			delete(a.Text, id)
			delete(a.Family, id)
		}
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("%s", strings.Join(conflicts, "\n"))
	}
	return nil
}

// setSame marks a case a target answered as the one it is held to.
func (a *Answers) setSame(id, target string) {
	if a.Same[id] == nil {
		a.Same[id] = map[string]bool{}
	}
	a.Same[id][target] = true
}

// unfold writes out the answers a target gave as the one it is held to, and
// what their setups changed.
func (a *Answers) unfold(target string) {
	other := a.Against[target]
	for id, same := range a.Same {
		if !same[target] {
			continue
		}
		if text, ok := a.Answer(id, target); ok {
			a.Text[id][target] = text
			setups := a.Setups[a.Family[id]][SetupKeyOf(text)]
			if theirs, ok := setups[other]; ok {
				setups[target] = theirs
			}
		}
		delete(same, target)
	}
}

// fold keeps of a target's answers those that differ from the ones of the
// target it is held to, in their setup's changes or in their text, the sites
// apart where the target names none; and of its setups those that the answers
// it keeps run.
func (a *Answers) fold(target string) {
	other, ok := a.Against[target]
	if !ok {
		return
	}
	kept := map[string]bool{} // family + setup key
	for id, byTarget := range a.Text {
		text, ok := byTarget[target]
		if !ok {
			continue
		}
		setups := a.Setups[a.Family[id]][SetupKeyOf(text)]
		theirs, ok := byTarget[other]
		if ok && (text == theirs || text == WithoutSite(theirs)) && setups[target] == setups[other] {
			a.setSame(id, target)
			delete(byTarget, target)
			continue
		}
		kept[a.Family[id]+"\x00"+SetupKeyOf(text)] = true
	}
	for fam, bySetup := range a.Setups {
		for key, byTarget := range bySetup {
			if !kept[fam+"\x00"+key] {
				delete(byTarget, target)
			}
		}
	}
}

// Write writes the answer files, the setup files and the index.
func (a *Answers) Write(dir string) error {
	if err := os.MkdirAll(answersDir(dir), 0o755); err != nil {
		return err
	}
	byFamily := map[string][]string{}
	for id, fam := range a.Family {
		byFamily[fam] = append(byFamily[fam], id)
	}
	if err := removeStale(answersDir(dir), byFamily); err != nil {
		return err
	}
	var index strings.Builder
	index.WriteString(a.Header)
	for _, t := range a.Targets {
		if on, ok := a.On[t]; ok {
			fmt.Fprintf(&index, recordedOnLine+"\n", t, on.Fixture, on.Readout)
		}
	}
	for _, t := range a.Targets {
		if other, ok := a.Against[t]; ok {
			fmt.Fprintf(&index, "# %s holds the answers that differ from %s's; %s is a case it answered as %s did.\n", t, other, sameCell, other)
		}
	}
	fmt.Fprintf(&index, "# Each case's result on each %s; equal letters in a row mean equal answers (answers/<family>.txt).\n", a.noun())
	index.WriteString("id")
	for _, t := range a.Targets {
		index.WriteString("\t" + t)
	}
	index.WriteString("\n")
	for _, fam := range sortedKeys(byFamily) {
		ids := byFamily[fam]
		sort.Strings(ids)
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: what each %s did with each case. Recorded by %s; never edit by hand.\n", fam, a.noun(), a.By)
		for _, id := range ids {
			fmt.Fprintf(&b, "\n== %s\n", id)
			letters := a.writeGroups(&b, a.Text[id])
			index.WriteString(id)
			for _, t := range a.Targets {
				text, ok := a.Text[id][t]
				if a.Same[id][t] {
					index.WriteString("\t" + sameCell)
					continue
				}
				if !ok {
					index.WriteString("\t")
					continue
				}
				fmt.Fprintf(&index, "\t%s %c", ResultOf(text), letters[text])
			}
			index.WriteString("\n")
		}
		if err := os.WriteFile(filepath.Join(answersDir(dir), fam+".txt"), []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	if err := a.writeSetups(dir); err != nil {
		return err
	}
	return os.WriteFile(indexPath(dir), []byte(index.String()), 0o644)
}

func removeStale[V any](dir string, keep map[string]V) error {
	old, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	for _, f := range old {
		if _, ok := keep[strings.TrimSuffix(filepath.Base(f), ".txt")]; !ok {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeSetups writes a setup file per family: each setup once, with what
// it changed on each target, targets with equal changes grouped.
func (a *Answers) writeSetups(dir string) error {
	if err := os.MkdirAll(setupsDir(dir), 0o755); err != nil {
		return err
	}
	if err := removeStale(setupsDir(dir), a.Setups); err != nil {
		return err
	}
	for _, fam := range sortedKeys(a.Setups) {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: what each setup changed from the baseline before its cases ran, on each %s. Recorded by %s; never edit by hand.\n", fam, a.noun(), a.By)
		for _, key := range sortedKeys(a.Setups[fam]) {
			b.WriteString("\n" + setupHeader + key)
			a.writeGroups(&b, a.Setups[fam][key])
		}
		if err := os.WriteFile(filepath.Join(setupsDir(dir), fam+".txt"), []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// writeGroups writes a text per target, targets with equal texts under one
// "-- " line, in the order their first target comes, and returns each
// text's letter.
func (a *Answers) writeGroups(b *strings.Builder, byTarget map[string]string) map[string]byte {
	var texts []string
	members := map[string][]string{}
	for _, t := range a.Targets {
		text, ok := byTarget[t]
		if !ok {
			continue
		}
		if _, seen := members[text]; !seen {
			texts = append(texts, text)
		}
		members[text] = append(members[text], t)
	}
	letters := map[string]byte{}
	for i, text := range texts {
		letters[text] = byte('A' + i%26)
		fmt.Fprintf(b, "-- %s\n%s", strings.Join(members[text], " "), text)
	}
	return letters
}

// WriteTargetFile writes a file of one target's, such as its baseline:
// dir/<kind>/<target>.txt, with a target's slash written as a dash.
func WriteTargetFile(dir, kind, target, header, text string) error {
	path := TargetFile(dir, kind, target)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(header+text), 0o644)
}

// ReadTargetFile reads a target's file less its first line, "" when there
// is none.
func ReadTargetFile(dir, kind, target string) string {
	b, err := os.ReadFile(TargetFile(dir, kind, target))
	if err != nil {
		return ""
	}
	_, rest, _ := strings.Cut(string(b), "\n")
	return rest
}

// TargetFile is the path of a target's file.
func TargetFile(dir, kind, target string) string {
	return filepath.Join(dir, kind, strings.ReplaceAll(target, "/", "-")+".txt")
}

// LineDiff writes the lines two texts differ in.
func LineDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	in := func(xs []string) map[string]int {
		m := map[string]int{}
		for _, x := range xs {
			m[x]++
		}
		return m
	}
	am, bm := in(al), in(bl)
	var out []string
	for _, l := range al {
		if bm[l] == 0 {
			out = append(out, "  - "+l)
		} else {
			bm[l]--
		}
	}
	for _, l := range bl {
		if am[l] == 0 {
			out = append(out, "  + "+l)
		} else {
			am[l]--
		}
	}
	return strings.Join(out, "\n")
}
