package ddlcorpus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// Answers is the committed answers (ddlcorpus.Answers), a release each
// target, with the fixture and the readout every release was recorded on,
// which the index's first line names.
type Answers struct {
	*ddlcorpus.Answers
	Fixture string // the fixture's hash when they were recorded
	Readout int    // the ReadoutRevision they were read with
}

// recordedBy is what records the answers, as the files' headers name it.
const recordedBy = "pg/catalog's TestDDLCorpus"

// noun is what the files' headers call a release.
const noun = "release"

func newAnswers() *Answers {
	a := &Answers{Answers: ddlcorpus.NewAnswers(targetNames(), recordedBy)}
	a.Noun = noun
	return a
}

// indexPath is the answers' index, whose first line ReadAnswers reads; the
// baseline and the objects are PostgreSQL's own files.
func indexPath(dir string) string { return filepath.Join(dir, "index.tsv") }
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
	shared, err := ddlcorpus.ReadAnswers(dir, targetNames(), recordedBy)
	if err != nil {
		return nil, err
	}
	shared.Noun = noun
	a := &Answers{Answers: shared}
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

// Result is what release did with the statement of case id: "ok", or the
// SQLSTATE it refused it with. It is false when the release has no answer
// to the case.
func (a *Answers) Result(id string, release int) (string, bool) {
	text, ok := a.Text[id][targetName(release)]
	if !ok {
		return "", false
	}
	if code := answerOf(text).Code; code != "" {
		return code, true
	}
	return "ok", true
}

// Changes is what release's answer to case id says the statement changed:
// each changed row's header line ("+ pg_class  table rel.t"), without its
// columns. It is false when the release has no answer to the case.
func (a *Answers) Changes(id string, release int) ([]string, bool) {
	text, ok := a.Text[id][targetName(release)]
	if !ok {
		return nil, false
	}
	var out []string
	in := false
	for _, l := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(l, "changes: "):
			in = true
		case in && isChangeHeader(l):
			out = append(out, l)
		}
	}
	return out, true
}

// isChangeHeader reports whether an answer's line heads a changed row: a
// mark (added, removed, changed, renamed), the catalog, and the row.
func isChangeHeader(l string) bool {
	for _, mark := range []string{"+ pg_", "- pg_", "~ pg_", "≈ pg_"} {
		if strings.HasPrefix(l, mark) {
			return true
		}
	}
	return false
}

// Merge replaces a release's answers with a recording's (ddlcorpus.Answers'
// MergeSome): a recording of some cases (Match) leaves every other case's
// answer, and each setup another case still runs, as it was.
func (a *Answers) Merge(rec *Recording) error {
	var cases []ddlcorpus.Recorded
	for _, g := range rec.Cases {
		cases = append(cases, ddlcorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: &rec.Answers[g.ID].Answer})
	}
	var asked func(string) bool
	if rec.Match != nil {
		asked = rec.Match.MatchString
	}
	return a.MergeSome(targetName(rec.Release), cases, asked)
}

// Write writes the answer files, the setup files and the index, which opens
// with the fixture and the readout.
func (a *Answers) Write(dir string) error {
	a.Header = fmt.Sprintf("# fixture %s readout %d\n", a.Fixture, a.Readout)
	return a.Answers.Write(dir)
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
