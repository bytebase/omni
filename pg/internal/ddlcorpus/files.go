package ddlcorpus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest"
)

// Answers is what the answer files hold: each case's answer text on each
// release it ran on.
type Answers struct {
	Family  map[string]string         // case id -> family
	Text    map[string]map[int]string // case id -> release -> answer text
	Fixture string                    // the fixture's hash when they were recorded
	Readout int                       // the ReadoutRevision they were read with
	// Setups is what each setup changed: family -> setup (its lines in an
	// answer's head, setupKey) -> release -> changes (design §6.5).
	Setups map[string]map[string]map[int]string
}

func newAnswers() *Answers {
	return &Answers{Family: map[string]string{}, Text: map[string]map[int]string{}, Setups: map[string]map[string]map[int]string{}}
}

// The answer files under a corpus directory.
func answersDir(dir string) string { return filepath.Join(dir, "answers") }
func setupsDir(dir string) string  { return filepath.Join(dir, "setups") }
func indexPath(dir string) string  { return filepath.Join(dir, "index.tsv") }
func baselinePath(dir string, r int) string {
	return filepath.Join(dir, "baseline", fmt.Sprintf("pg%d.txt", r))
}
func objectsPath(dir string, r int) string {
	return filepath.Join(dir, "objects", fmt.Sprintf("pg%d.tsv", r))
}

// ObjectsPath is where a release's fixture objects are committed.
func ObjectsPath(dir string, release int) string { return objectsPath(dir, release) }

// ReadoutRevision is the revision of what a readout reads and how it writes
// it (design §6.2). Raise it with a change that alters answers the fixture
// did not: answers of another revision are not compared by the fixture
// check, and every release records again.
//   - 2: reltoastoptions, temporary TOAST tables left out, pg_temp_N and the
//     clone's name normalized in errors and notices, the session's
//     search_path pinned to its default while reading, the oids in a
//     catalog key's detail written {oid}.
//   - 3: a notice repeated at once written once.
const ReadoutRevision = 3

// FixtureHash names the fixture's contents, so that a recording can tell a
// change of the fixture alone.
func (c *Corpus) FixtureHash() string {
	h := sha256.New()
	for _, f := range c.Fixture {
		fmt.Fprintf(h, "%s\x00%s\x00", f.Name, f.Text)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ReadAnswers reads the answer files of a corpus directory; a directory
// with none reads as empty.
func ReadAnswers(dir string) (*Answers, error) {
	a := newAnswers()
	files, err := filepath.Glob(filepath.Join(answersDir(dir), "*.txt"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		family := strings.TrimSuffix(filepath.Base(f), ".txt")
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := a.parse(family, string(b)); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	if files, err = filepath.Glob(filepath.Join(setupsDir(dir), "*.txt")); err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := a.parseSetups(strings.TrimSuffix(filepath.Base(f), ".txt"), string(b)); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	if b, err := os.ReadFile(indexPath(dir)); err == nil {
		first, _, _ := strings.Cut(string(b), "\n")
		// "# fixture <hash>", and " readout <n>" from revision 2 on.
		f, r, ok := strings.Cut(strings.TrimPrefix(first, "# fixture "), " readout ")
		a.Fixture, a.Readout = f, 1
		if ok {
			if a.Readout, err = strconv.Atoi(r); err != nil {
				return nil, fmt.Errorf("%s: readout revision %q", indexPath(dir), r)
			}
		}
	}
	return a, nil
}

// setupHeader opens a setup in a setup file; the setup's lines follow it,
// as an answer's head writes them, and then its release groups.
const setupHeader = "== setup\n"

func (a *Answers) parseSetups(family, text string) error {
	bySetup := map[string]map[int]string{}
	a.Setups[family] = bySetup
	var key strings.Builder
	var cur map[int]string
	var releases []int
	var body strings.Builder
	flush := func() {
		for _, r := range releases {
			cur[r] = body.String()
		}
		releases = nil
		body.Reset()
	}
	for i, line := range strings.SplitAfter(text, "\n") {
		switch {
		case line == "" || line == "\n" || (strings.HasPrefix(line, "#") && cur == nil && key.Len() == 0):
		case line == setupHeader:
			flush()
			cur = nil
			key.Reset()
		case cur == nil && (strings.HasPrefix(line, setupPrefix) || key.Len() > 0 && strings.HasPrefix(line, setupIndent)):
			key.WriteString(line)
		case strings.HasPrefix(line, "-- "):
			if cur == nil {
				if key.Len() == 0 {
					return fmt.Errorf("line %d: a release group outside a setup", i+1)
				}
				if _, ok := bySetup[key.String()]; ok {
					return fmt.Errorf("line %d: setup twice", i+1)
				}
				cur = map[int]string{}
				bySetup[key.String()] = cur
			}
			flush()
			for _, f := range strings.Fields(strings.TrimPrefix(line, "-- ")) {
				n, err := strconv.Atoi(f)
				if err != nil {
					return fmt.Errorf("line %d: release %q", i+1, f)
				}
				releases = append(releases, n)
			}
		default:
			if releases == nil {
				return fmt.Errorf("line %d: a line outside a release group", i+1)
			}
			body.WriteString(line)
		}
	}
	flush()
	return nil
}

func (a *Answers) parse(family, text string) error {
	var id string
	var releases []int
	var body strings.Builder
	flush := func() {
		if id != "" && releases != nil {
			for _, r := range releases {
				a.Text[id][r] = body.String()
			}
		}
		releases = nil
		body.Reset()
	}
	for i, line := range strings.SplitAfter(text, "\n") {
		switch {
		case line == "" || line == "\n" || (strings.HasPrefix(line, "#") && id == ""):
			// Blank lines separate cases; an answer holds none, since
			// every continuation line of a value is indented.
		case strings.HasPrefix(line, "== "):
			flush()
			id = strings.TrimSuffix(strings.TrimPrefix(line, "== "), "\n")
			if _, ok := a.Text[id]; ok {
				return fmt.Errorf("line %d: case %s twice", i+1, id)
			}
			a.Text[id] = map[int]string{}
			a.Family[id] = family
		case strings.HasPrefix(line, "-- "):
			flush()
			for _, f := range strings.Fields(strings.TrimPrefix(line, "-- ")) {
				n, err := strconv.Atoi(f)
				if err != nil {
					return fmt.Errorf("line %d: release %q", i+1, f)
				}
				releases = append(releases, n)
			}
		default:
			if releases == nil {
				return fmt.Errorf("line %d: an answer line outside a release group", i+1)
			}
			body.WriteString(line)
		}
	}
	flush()
	return nil
}

// Result is what release did with the statement of case id: "ok", or the
// SQLSTATE it refused it with. It is false when the release has no answer
// to the case.
func (a *Answers) Result(id string, release int) (string, bool) {
	text, ok := a.Text[id][release]
	if !ok {
		return "", false
	}
	if code := answerOf(text).Code; code != "" {
		return code, true
	}
	return "ok", true
}

// Merge replaces a release's answers with a recording's: the cases it ran
// get their new answers, and cases it was asked for and no longer runs lose
// that release; so do the setups. A recording of some cases (Match) leaves
// every other case's answer, and each setup another case still runs, as it
// was. It fails when one setup changed two cases' catalogs otherwise, which
// the clones should make impossible.
func (a *Answers) Merge(rec *Recording) error {
	asked := func(id string) bool { return rec.Match == nil || rec.Match.MatchString(id) }
	kept := map[string]bool{} // family + setup key, which a case not asked for runs
	for id, byRelease := range a.Text {
		if text, ok := byRelease[rec.Release]; ok && !asked(id) {
			kept[a.Family[id]+"\x00"+setupKeyOf(text)] = true
		}
	}
	for fam, bySetup := range a.Setups {
		for key, byRelease := range bySetup {
			if !kept[fam+"\x00"+key] {
				delete(byRelease, rec.Release)
			}
			if len(byRelease) == 0 {
				delete(bySetup, key)
			}
		}
		if len(bySetup) == 0 {
			delete(a.Setups, fam)
		}
	}
	ran := map[string]bool{}
	var conflicts []string
	for _, g := range rec.Cases {
		ran[g.ID] = true
		if a.Text[g.ID] == nil {
			a.Text[g.ID] = map[int]string{}
		}
		a.Family[g.ID] = g.Family
		ans := rec.Answers[g.ID]
		a.Text[g.ID][rec.Release] = ans.Text()
		if len(g.Setup) == 0 {
			continue
		}
		if a.Setups[g.Family] == nil {
			a.Setups[g.Family] = map[string]map[int]string{}
		}
		key := setupKey(g.Setup)
		if a.Setups[g.Family][key] == nil {
			a.Setups[g.Family][key] = map[int]string{}
		}
		if prev, ok := a.Setups[g.Family][key][rec.Release]; ok && prev != ans.SetupText() {
			conflicts = append(conflicts, fmt.Sprintf("PostgreSQL %d: the setup of %s changed the catalogs otherwise than the same setup of another case:\n%s",
				rec.Release, g.ID, lineDiff(prev, ans.SetupText())))
			continue
		}
		a.Setups[g.Family][key][rec.Release] = ans.SetupText()
	}
	for id, byRelease := range a.Text {
		if !ran[id] && asked(id) {
			delete(byRelease, rec.Release)
		}
		if len(byRelease) == 0 {
			delete(a.Text, id)
			delete(a.Family, id)
		}
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("%s", strings.Join(conflicts, "\n"))
	}
	return nil
}

// Write writes the answer files and the index.
func (a *Answers) Write(dir string) error {
	if err := os.MkdirAll(answersDir(dir), 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(answersDir(dir), "*.txt"))
	byFamily := map[string][]string{}
	for id, fam := range a.Family {
		byFamily[fam] = append(byFamily[fam], id)
	}
	for _, f := range old {
		if _, ok := byFamily[strings.TrimSuffix(filepath.Base(f), ".txt")]; !ok {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	var index strings.Builder
	fmt.Fprintf(&index, "# fixture %s readout %d\n", a.Fixture, a.Readout)
	index.WriteString("# Each case's result on each release; equal letters in a row mean equal answers (answers/<family>.txt).\n")
	index.WriteString("id")
	for _, r := range Releases {
		fmt.Fprintf(&index, "\t%d", r)
	}
	index.WriteString("\n")
	for _, fam := range sortedKeys(byFamily) {
		ids := byFamily[fam]
		sort.Strings(ids)
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: what each release did with each case. Recorded by pg/catalog's TestDDLCorpus; never edit by hand.\n", fam)
		for _, id := range ids {
			fmt.Fprintf(&b, "\n== %s\n", id)
			byRelease := a.Text[id]
			var groups []string
			members := map[string][]int{}
			for _, r := range Releases {
				t, ok := byRelease[r]
				if !ok {
					continue
				}
				if _, seen := members[t]; !seen {
					groups = append(groups, t)
				}
				members[t] = append(members[t], r)
			}
			index.WriteString(id)
			letter := map[string]byte{}
			for i, t := range groups {
				letter[t] = byte('A' + i%26)
			}
			for _, r := range Releases {
				t, ok := byRelease[r]
				if !ok {
					index.WriteString("\t")
					continue
				}
				fmt.Fprintf(&index, "\t%s %c", resultOf(t), letter[t])
			}
			index.WriteString("\n")
			for _, t := range groups {
				var rs []string
				for _, r := range members[t] {
					rs = append(rs, strconv.Itoa(r))
				}
				fmt.Fprintf(&b, "-- %s\n%s", strings.Join(rs, " "), t)
			}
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

// writeSetups writes a setup file per family: each setup once, with what
// it changed on each release, releases with equal changes grouped.
func (a *Answers) writeSetups(dir string) error {
	if err := os.MkdirAll(setupsDir(dir), 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(setupsDir(dir), "*.txt"))
	for _, f := range old {
		if _, ok := a.Setups[strings.TrimSuffix(filepath.Base(f), ".txt")]; !ok {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	for _, fam := range sortedKeys(a.Setups) {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: what each setup changed from the baseline before its cases ran, on each release. Recorded by pg/catalog's TestDDLCorpus; never edit by hand.\n", fam)
		for _, key := range sortedKeys(a.Setups[fam]) {
			b.WriteString("\n" + setupHeader + key)
			writeGroups(&b, a.Setups[fam][key])
		}
		if err := os.WriteFile(filepath.Join(setupsDir(dir), fam+".txt"), []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// writeGroups writes a text per release, releases with equal texts under
// one "-- " line, in the order their first release comes.
func writeGroups(b *strings.Builder, byRelease map[int]string) {
	var groups []string
	members := map[string][]string{}
	for _, r := range Releases {
		t, ok := byRelease[r]
		if !ok {
			continue
		}
		if _, seen := members[t]; !seen {
			groups = append(groups, t)
		}
		members[t] = append(members[t], strconv.Itoa(r))
	}
	for _, t := range groups {
		fmt.Fprintf(b, "-- %s\n%s", strings.Join(members[t], " "), t)
	}
}

// resultOf is an answer's result, as the index writes it: ok or the SQLSTATE.
func resultOf(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if r, ok := strings.CutPrefix(l, "result: "); ok {
			if code, ok := strings.CutPrefix(r, "ERROR "); ok {
				return code
			}
			return r
		}
	}
	return "?"
}

// WriteRelease writes a recording's baseline and objects.
func WriteRelease(dir string, rec *Recording) error {
	for _, f := range releaseFiles(dir, rec) {
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f.path, []byte(f.text), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// releaseFiles is what WriteRelease writes: the release's baseline and the
// objects its cases were generated from.
func releaseFiles(dir string, rec *Recording) []struct{ path, text string } {
	return []struct{ path, text string }{
		{baselinePath(dir, rec.Release), baselineHeader(rec.Release, rec.Pin) + rec.Baseline},
		{objectsPath(dir, rec.Release), rec.Objects.Text()},
	}
}

// baselineHeader opens a release's baseline, naming the pin it was read on.
func baselineHeader(release int, pin enginetest.Pin) string {
	return fmt.Sprintf("# PostgreSQL %d (%s): every catalog row that names an object of the fixture, before any case.\n", release, pin)
}

// RecordedOn reports whether release's committed answers were recorded on
// pin, as its baseline's header names it.
func RecordedOn(dir string, release int, pin enginetest.Pin) bool {
	b, err := os.ReadFile(baselinePath(dir, release))
	return err == nil && strings.HasPrefix(string(b), baselineHeader(release, pin))
}

// CheckReleaseFiles fails a recording whose baseline or objects differ from
// the committed ones, which a recording of some cases leaves as they are:
// its answers would then not be the answers of the committed fixture.
func CheckReleaseFiles(dir string, rec *Recording) []string {
	var problems []string
	for _, f := range releaseFiles(dir, rec) {
		b, err := os.ReadFile(f.path)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		if string(b) != f.text {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d writes %s otherwise than it is committed:\n%s", rec.Release, f.path, lineDiff(string(b), f.text)))
		}
	}
	return problems
}

// ReadBaseline reads a release's committed baseline, "" when there is none.
func ReadBaseline(dir string, release int) string {
	b, err := os.ReadFile(baselinePath(dir, release))
	if err != nil {
		return ""
	}
	_, rest, _ := strings.Cut(string(b), "\n")
	return rest
}
