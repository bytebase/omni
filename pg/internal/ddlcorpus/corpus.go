// Package ddlcorpus records what each DDL statement of a corpus does to
// PostgreSQL's system catalogs on every release Bytebase supports, and holds
// the corpus to its checks. The design is
// docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md; the corpus
// lives in pg/catalog/testdata/exec, and pg/catalog's TestDDLCorpus drives
// this package.
package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Releases are the major releases the corpus answers for, and the pin role
// of each in pg/testdata/pins.tsv.
var Releases = []int{12, 13, 14, 15, 16, 17, 18}

// PinRole is the pins.tsv row a release records on.
func PinRole(release int) string { return fmt.Sprintf("pg%d", release) }

// A Corpus is the corpus's inputs.
type Corpus struct {
	Dir        string
	Fixture    []FixtureFile
	Families   []*Family
	Kinds      []Kind
	Dependents []Dependent
	Swaps      []Swap
}

// A FixtureFile builds part of the fixture: a family's objects on every
// release, or what a later release adds (name.pg15.sql runs on 15 and after).
type FixtureFile struct {
	Name string
	Text string
	From int
}

// A Family is one case file and its answers.
type Family struct {
	Name  string
	Cases []Case
}

// A Case is one row of a case file.
type Case struct {
	ID        string
	Op        string
	Intent    Intent
	Releases  Range
	Setup     string
	Statement string
	Line      int
}

// A Kind is a representative of a kind family: the objects the kind
// mutation swaps a marker's object for.
type Kind struct {
	Family   string // relation, type, routine, constraint
	Object   string // its path in the fixture
	Label    string
	Parent   bool // has children, so a template's [ONLY] matters
	Releases Range
}

// A Dependent is a way something can depend on an object of a type: the
// dependent mutation builds it in setup.
type Dependent struct {
	Type  string // column, relation, type, function, sequence
	Label string
	Setup string // with {rel}, {col}, {other}, {schema}, {obj} and, for a routine, {call}
	// On are the relation kinds (pg_class.relkind letters) the dependent
	// can be built on, the column's relation's for a column, or the routine
	// kinds (pg_proc.prokind letters) for a routine: "*" for any.
	On       string
	Releases Range
}

// builds reports whether a dependent can be built on a relation of a kind;
// "" is an object that is not a relation.
func (d Dependent) builds(relkind string) bool {
	return d.On == "*" || relkind != "" && strings.Contains(d.On, relkind)
}

// A Swap is a value a mutation writes: a system built-in, a collision
// target, a name-resolution shadow, a long-name setup or a value marker's
// replacement.
type Swap struct {
	Mutation string // system, collision, nameres, long, type, expr, opts, coll
	For      string // the family or kind it applies to
	Label    string
	Value    string
	Releases Range
}

// A Range is a set of releases: "12+", "15+", "12-17", "14".
type Range struct{ From, To int }

func (r Range) Has(release int) bool { return release >= r.From && release <= r.To }

func (r Range) String() string {
	switch {
	case r.From == r.To:
		return strconv.Itoa(r.From)
	case r.To >= Releases[len(Releases)-1]:
		return fmt.Sprintf("%d+", r.From)
	default:
		return fmt.Sprintf("%d-%d", r.From, r.To)
	}
}

const maxRelease = 99

func parseRange(s string) (Range, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Range{Releases[0], maxRelease}, nil
	}
	if from, ok := strings.CutSuffix(s, "+"); ok {
		n, err := strconv.Atoi(from)
		if err != nil {
			return Range{}, fmt.Errorf("release range %q", s)
		}
		return Range{n, maxRelease}, nil
	}
	if from, to, ok := strings.Cut(s, "-"); ok {
		a, err1 := strconv.Atoi(from)
		b, err2 := strconv.Atoi(to)
		if err1 != nil || err2 != nil || a > b {
			return Range{}, fmt.Errorf("release range %q", s)
		}
		return Range{a, b}, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return Range{}, fmt.Errorf("release range %q", s)
	}
	return Range{n, n}, nil
}

// An Intent is what a case means to show, by release: "success", "skip", or
// the site it means to hit, a message format, prefixed with its function
// where the format is not unique ("ATExecDropColumn: cannot drop ...").
// Ranges are written "12-14 cannot … | 15+ success".
type Intent []IntentPart

type IntentPart struct {
	Releases Range
	Want     string
}

// At is the intent on a release, "" when the case states none there.
func (in Intent) At(release int) string {
	for _, p := range in {
		if p.Releases.Has(release) {
			return p.Want
		}
	}
	return ""
}

var rangePrefix = regexp.MustCompile(`^([0-9]+(?:\+|-[0-9]+)?) `)

func parseIntent(s string) (Intent, error) {
	parts := strings.Split(s, " | ")
	if len(parts) == 1 {
		return Intent{{Range{Releases[0], maxRelease}, strings.TrimSpace(s)}}, nil
	}
	var in Intent
	for _, p := range parts {
		m := rangePrefix.FindStringSubmatch(p)
		if m == nil {
			return nil, fmt.Errorf("intent part %q names no release range", p)
		}
		r, err := parseRange(m[1])
		if err != nil {
			return nil, err
		}
		in = append(in, IntentPart{r, strings.TrimSpace(p[len(m[0]):])})
	}
	return in, nil
}

// Load reads the corpus in dir.
func Load(dir string) (*Corpus, error) {
	c := &Corpus{Dir: dir}
	fixtures, err := filepath.Glob(filepath.Join(dir, "fixture", "*.sql"))
	if err != nil {
		return nil, err
	}
	sort.Strings(fixtures)
	for _, f := range fixtures {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		ff := FixtureFile{Name: filepath.Base(f), Text: string(b), From: Releases[0]}
		if m := releaseSuffix.FindStringSubmatch(ff.Name); m != nil {
			ff.From, _ = strconv.Atoi(m[1])
		}
		c.Fixture = append(c.Fixture, ff)
	}
	// A release's file runs after the file it adds to: 10-relations.sql,
	// then 10-relations.pg15.sql.
	sort.SliceStable(c.Fixture, func(i, j int) bool {
		a, b := c.Fixture[i], c.Fixture[j]
		sa, sb := releaseSuffix.ReplaceAllString(a.Name, ".sql"), releaseSuffix.ReplaceAllString(b.Name, ".sql")
		if sa != sb {
			return sa < sb
		}
		return a.From < b.From
	})
	families, err := filepath.Glob(filepath.Join(dir, "cases", "*.tsv"))
	if err != nil {
		return nil, err
	}
	sort.Strings(families)
	ids := map[string]string{}
	for _, f := range families {
		fam := &Family{Name: strings.TrimSuffix(filepath.Base(f), ".tsv")}
		err := readTSV(f, 6, func(line int, cells []string) error {
			cs := Case{ID: cells[0], Op: cells[1], Setup: cells[4], Statement: cells[5], Line: line}
			var err error
			if cs.Intent, err = parseIntent(cells[2]); err != nil {
				return err
			}
			if cs.Releases, err = parseRange(cells[3]); err != nil {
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
		c.Families = append(c.Families, fam)
	}
	if err := readTSV(filepath.Join(dir, "kinds.tsv"), 5, func(_ int, cells []string) error {
		r, err := parseRange(cells[4])
		c.Kinds = append(c.Kinds, Kind{Family: cells[0], Object: cells[1], Label: cells[2], Parent: cells[3] == "parent", Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	if err := readTSV(filepath.Join(dir, "dependents.tsv"), 5, func(_ int, cells []string) error {
		r, err := parseRange(cells[4])
		c.Dependents = append(c.Dependents, Dependent{Type: cells[0], Label: cells[1], Setup: cells[2], On: cells[3], Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	if err := readTSV(filepath.Join(dir, "swaps.tsv"), 5, func(_ int, cells []string) error {
		r, err := parseRange(cells[4])
		c.Swaps = append(c.Swaps, Swap{Mutation: cells[0], For: cells[1], Label: cells[2], Value: cells[3], Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	return c, nil
}

var releaseSuffix = regexp.MustCompile(`\.pg([0-9]+)\.sql$`)

// readTSV calls fn with each row of a tab-separated file, skipping blank and
// comment lines; every row has n cells.
func readTSV(path string, n int, fn func(line int, cells []string) error) error {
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

// FixtureFor is the fixture files a release runs, in order.
func (c *Corpus) FixtureFor(release int) []FixtureFile {
	var out []FixtureFile
	for _, f := range c.Fixture {
		if release >= f.From {
			out = append(out, f)
		}
	}
	return out
}
