package ddlcorpus

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// A Family is one case file: cases/<family>.tsv.
type Family struct {
	Name  string
	Cases []Case
}

// A Case is one row of a case file: id, operation, intent, releases, setup
// and statement, tab-separated.
type Case struct {
	ID        string
	Op        string
	Intent    Intent
	Releases  Range
	Setup     string
	Statement string
	File      string
	Line      int
}

// An Intent is what a case means to show on each target: "success", or what
// the engine names the failure it means to hit, which the engine reads. The
// checks here read "success", "error <code>", the first error's, and "crash",
// each with a warning the answer must also hold where the code does not say
// why: "error 1005 warning 150 not found in the data dictionary" is error 1005
// and a warning 150 whose text holds the words, which may be left out.
// Parts are separated by " | " and each may start with a scope: a release
// range, profiles after an @, or both, as in
// "8.0.16+ success | 5.7@lctn0 error 1146 | @lctn1,lctn2 error 1050", or
// "-8.0.12 error 1064 | success" for every release up to 8.0.12. A range of
// several spans is a scope too: "10.11.12-10.11, 11.4.6+ success | error 1025".
// The first part whose scope holds a target is the intent there, so a part
// with no scope comes last, and no part's scope lies inside an earlier
// part's. An empty intent states none: the case asks what each target does.
type Intent []IntentPart

type IntentPart struct {
	Releases Range
	Profiles []string // none: every profile
	Want     string
}

// At is the intent on a target, "" when the case states none there.
func (in Intent) At(t Target) string {
	for _, p := range in {
		if p.Releases.Has(t.Release) && (len(p.Profiles) == 0 || contains(p.Profiles, t.Profile)) {
			return p.Want
		}
	}
	return ""
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

var scopePrefix = func() *regexp.Regexp {
	const span = `(?:[0-9][0-9.]*(?:\+|-[0-9][0-9.]*)?|-[0-9][0-9.]*)`
	return regexp.MustCompile(`^(` + span + `(?:, ?` + span + `)*)?(?:@([a-z0-9_,]+))? `)
}()

// ParseIntent reads an intent.
func ParseIntent(s string) (Intent, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var in Intent
	for _, p := range strings.Split(s, " | ") {
		p = strings.TrimSpace(p)
		part := IntentPart{Want: p}
		if m := scopePrefix.FindStringSubmatch(p); m != nil && m[0] != " " {
			r, err := ParseRange(m[1])
			if err != nil {
				return nil, err
			}
			part.Releases = r
			if m[2] != "" {
				part.Profiles = strings.Split(m[2], ",")
			}
			part.Want = strings.TrimSpace(p[len(m[0]):])
		}
		if part.Want == "" {
			return nil, fmt.Errorf("intent part %q states nothing", p)
		}
		in = append(in, part)
	}
	for i, p := range in {
		if p.unscoped() && i < len(in)-1 {
			return nil, fmt.Errorf("intent part %q names no release or profile, so the parts after it never hold: write it last", p.Want)
		}
		for _, q := range in[:i] {
			if q.covers(p) {
				return nil, fmt.Errorf("intent part %q never holds: %q before it holds on every target it names", p.Want, q.Want)
			}
		}
	}
	return in, nil
}

func (p IntentPart) unscoped() bool {
	return len(p.Releases) == 0 && len(p.Profiles) == 0
}

// covers reports whether p holds on every target q names.
func (p IntentPart) covers(q IntentPart) bool {
	if len(p.Profiles) > 0 {
		if len(q.Profiles) == 0 {
			return false
		}
		for _, x := range q.Profiles {
			if !contains(p.Profiles, x) {
				return false
			}
		}
	}
	return p.Releases.covers(q.Releases)
}

// covers reports whether each span of s lies inside one of r's.
func (r Range) covers(s Range) bool {
	if len(r) == 0 {
		return true
	}
	for _, x := range s {
		if !slices.ContainsFunc(r, func(y Span) bool { return y.covers(x) }) {
			return false
		}
	}
	return len(s) > 0
}

// covers reports whether s holds every release t does. A lower bound
// stands for its release and those after it, the first of them the bound
// itself; an upper bound for its release and those it is a prefix of
// ("8.0" holds 8.0.46).
func (s Span) covers(t Span) bool {
	lowerOK := s.From == nil || t.From != nil && padCompare(s.From, t.From, 0) <= 0
	upperOK := s.To == nil || t.To != nil && padCompare(t.To, s.To, math.MaxInt) <= 0
	return lowerOK && upperOK
}

// padCompare compares two releases as if the shorter went on with pad.
func padCompare(v, w Version, pad int) int {
	for i := 0; i < len(v) || i < len(w); i++ {
		a, b := pad, pad
		if i < len(v) {
			a = v[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			if a < b {
				return -1
			}
			return 1
		}
	}
	return 0
}

// LoadFamilies reads every case file of a corpus: dir/cases/*.tsv.
func LoadFamilies(dir string) ([]*Family, error) {
	files, err := filepath.Glob(filepath.Join(dir, "cases", "*.tsv"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []*Family
	ids := map[string]string{}
	for _, f := range files {
		fam := &Family{Name: strings.TrimSuffix(filepath.Base(f), ".tsv")}
		err := ReadTSV(f, 6, func(line int, cells []string) error {
			cs := Case{ID: cells[0], Op: cells[1], Setup: cells[4], Statement: cells[5], File: filepath.Base(f), Line: line}
			var err error
			if cs.Intent, err = ParseIntent(cells[2]); err != nil {
				return err
			}
			if cs.Releases, err = ParseRange(cells[3]); err != nil {
				return err
			}
			if strings.Contains(cs.ID, "/") {
				return fmt.Errorf("case id %q holds a /, which generated ids use", cs.ID)
			}
			if prev, ok := ids[cs.ID]; ok {
				return fmt.Errorf("case id %q is also at %s", cs.ID, prev)
			}
			ids[cs.ID] = fmt.Sprintf("%s:%d", filepath.Base(f), line)
			fam.Cases = append(fam.Cases, cs)
			return nil
		})
		if err != nil {
			return nil, err
		}
		out = append(out, fam)
	}
	return out, nil
}

// A FixtureFile builds part of the fixture. A file named "name@range.sql"
// runs on the releases of its range, after "name.sql".
type FixtureFile struct {
	Name     string
	Text     string
	Releases Range
}

// LoadFixture reads dir/fixture/*.sql, in the order they run.
func LoadFixture(dir string) ([]FixtureFile, error) {
	files, err := filepath.Glob(filepath.Join(dir, "fixture", "*.sql"))
	if err != nil {
		return nil, err
	}
	var out []FixtureFile
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		ff := FixtureFile{Name: filepath.Base(f), Text: string(b)}
		base := strings.TrimSuffix(ff.Name, ".sql")
		if _, r, ok := strings.Cut(base, "@"); ok {
			if ff.Releases, err = ParseRange(r); err != nil {
				return nil, fmt.Errorf("%s: %w", f, err)
			}
		}
		out = append(out, ff)
	}
	stem := func(name string) string {
		s, _, _ := strings.Cut(strings.TrimSuffix(name, ".sql"), "@")
		return s
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := stem(out[i].Name), stem(out[j].Name)
		if a != b {
			return a < b
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// FixtureFor is the fixture files a release runs, in order.
func FixtureFor(files []FixtureFile, release Version) []FixtureFile {
	var out []FixtureFile
	for _, f := range files {
		if f.Releases.Has(release) {
			out = append(out, f)
		}
	}
	return out
}

// ReadTSV calls fn with each row of a tab-separated file, skipping blank and
// comment lines; every row has n cells.
func ReadTSV(path string, n int, fn func(line int, cells []string) error) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cells := strings.Split(line, "\t")
		if len(cells) != n {
			return fmt.Errorf("%s:%d: want %d tab-separated cells, got %d", path, i+1, n, len(cells))
		}
		if err := fn(i+1, cells); err != nil {
			return fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
	}
	return nil
}
