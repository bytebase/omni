// Package ddlcorpus records what each DDL statement of a corpus does to
// PostgreSQL's system catalogs on every release Bytebase supports, and holds
// the corpus to its checks. The design is
// docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md; the corpus
// lives in pg/catalog/testdata/exec, and pg/catalog's TestDDLCorpus drives
// this package. What every engine's corpus shares (the case files, the
// templates, the answers and their files) is enginetest/ddlcorpus.
package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// Releases are the major releases the corpus answers for, and the pin role
// of each in pg/testdata/pins.tsv.
var Releases = []int{12, 13, 14, 15, 16, 17, 18}

// PinRole is the pins.tsv row a release records on.
func PinRole(release int) string { return fmt.Sprintf("pg%d", release) }

// versionOf is a release as the shared corpus code names it.
func versionOf(release int) ddlcorpus.Version { return ddlcorpus.Version{release} }

// targetName is a release's name in the answer files and the index: "18".
func targetName(release int) string { return strconv.Itoa(release) }

// targetNames are the index's columns, a release each.
func targetNames() []string {
	out := make([]string, len(Releases))
	for i, r := range Releases {
		out[i] = targetName(r)
	}
	return out
}

// Clauses are the clause markers a template may hold.
var Clauses = []string{"IF EXISTS", "IF NOT EXISTS", "OR REPLACE", "CASCADE", "ONLY"}

// A Corpus is the corpus's inputs. A case's intent is "success", "skip", or
// the site it means to hit: a message format, prefixed with its function
// where the format is not unique ("ATExecDropColumn: cannot drop ...").
type Corpus struct {
	Dir        string
	Fixture    []ddlcorpus.FixtureFile
	Families   []*ddlcorpus.Family
	Kinds      []Kind
	Dependents []Dependent
	Swaps      []Swap
}

// A Kind is a representative of a kind family: the objects the kind
// mutation swaps a marker's object for.
type Kind struct {
	Family   string // relation, type, routine, constraint
	Object   string // its path in the fixture
	Label    string
	Parent   bool // has children, so a template's [ONLY] matters
	Releases ddlcorpus.Range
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
	Releases ddlcorpus.Range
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
	Releases ddlcorpus.Range
}

// Load reads the corpus in dir.
func Load(dir string) (*Corpus, error) {
	c := &Corpus{Dir: dir}
	fixtures, err := filepath.Glob(filepath.Join(dir, "fixture", "*.sql"))
	if err != nil {
		return nil, err
	}
	sort.Strings(fixtures)
	// A fixture file builds a family's objects on every release, or what a
	// later release adds: name.pg15.sql runs on 15 and after.
	from := map[string]int{}
	for _, f := range fixtures {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		ff := ddlcorpus.FixtureFile{Name: filepath.Base(f), Text: string(b)}
		if m := releaseSuffix.FindStringSubmatch(ff.Name); m != nil {
			n, _ := strconv.Atoi(m[1])
			ff.Releases = ddlcorpus.Range{{From: versionOf(n)}}
			from[ff.Name] = n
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
		return from[a.Name] < from[b.Name]
	})
	if c.Families, err = ddlcorpus.LoadFamilies(dir); err != nil {
		return nil, err
	}
	if err := ddlcorpus.ReadTSV(filepath.Join(dir, "kinds.tsv"), 5, func(_ int, cells []string) error {
		r, err := ddlcorpus.ParseRange(cells[4])
		c.Kinds = append(c.Kinds, Kind{Family: cells[0], Object: cells[1], Label: cells[2], Parent: cells[3] == "parent", Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	if err := ddlcorpus.ReadTSV(filepath.Join(dir, "dependents.tsv"), 5, func(_ int, cells []string) error {
		r, err := ddlcorpus.ParseRange(cells[4])
		c.Dependents = append(c.Dependents, Dependent{Type: cells[0], Label: cells[1], Setup: cells[2], On: cells[3], Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	if err := ddlcorpus.ReadTSV(filepath.Join(dir, "swaps.tsv"), 5, func(_ int, cells []string) error {
		r, err := ddlcorpus.ParseRange(cells[4])
		c.Swaps = append(c.Swaps, Swap{Mutation: cells[0], For: cells[1], Label: cells[2], Value: cells[3], Releases: r})
		return err
	}); err != nil {
		return nil, err
	}
	return c, nil
}

var releaseSuffix = regexp.MustCompile(`\.pg([0-9]+)\.sql$`)

// FixtureFor is the fixture files a release runs, in order.
func (c *Corpus) FixtureFor(release int) []ddlcorpus.FixtureFile {
	return ddlcorpus.FixtureFor(c.Fixture, versionOf(release))
}
