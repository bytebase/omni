package ddlcorpus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
)

// A Dialect is what writing a target's cases has to know of its engine: the
// kinds of its objects, its limits on names, and what a mutation writes.
type Dialect struct {
	// Kinds are the kinds of the fixture's objects, in the order of the
	// objects files, and those of the names a case creates.
	Kinds []Kind
	// Container is the kind that holds the others, whose name is the first
	// part of their paths: a database, or a schema. ContainerID is its name in
	// the ids of mutations: "db" for missing-db:rel.t_plain.
	Container, ContainerID string
	// Home is the container a name the statement creates goes in when it
	// writes none.
	Home string
	// IfMissing are the clause markers that excuse a missing object (IF
	// EXISTS), and IfTaken those that excuse a name already taken (IF NOT
	// EXISTS, OR REPLACE). A template may hold these.
	IfMissing, IfTaken []string
	// Values are the kinds of value a template may mark, as {column:z INT};
	// nil for type, expr, opts and coll. The generator varies no value: Mutate
	// may, by the tokens of the subject's template.
	Values []string
	// MaxName is the longest name the target takes, in characters.
	MaxName int
	// Taken are the names a new name of a kind is written as to collide:
	// those of the fixture's objects that stand in its way in the container
	// it is created in ("" for a kind none holds), or on table, the case's
	// first object with parts ("" for none).
	Taken func(objs *Objects, kind, container, table string) []string
	// SplitSetup splits a case's setup into the statements the engine runs
	// one at a time, as the batches of a script; nil for a setup run whole.
	SplitSetup func(setup string) []string
	// Mutate adds the engine's own mutations of a case as written, before
	// those every engine has; nil for none.
	Mutate func(s *Subject) ([]Generated, error)
}

// A Kind is a kind of object: one the fixture holds, or only one a new name
// is of, where the engine lists the objects as another kind (a view as a
// table).
type Kind struct {
	Name   string
	Holder Holder
	// HasParts says objects of the kind have parts: the kind mutation swaps
	// them for kinds.tsv's, and a new part's name collides on them.
	HasParts bool
	// Missing is the name the missing: mutation writes, of no object of the
	// fixture.
	Missing string
	// CaseFolded says the case: mutation writes a new name of the kind in
	// upper case: a setting or a collation decides how such names are stored
	// and found.
	CaseFolded bool
	// MaxName is the kind's own limit on names; 0 for the dialect's.
	MaxName int
}

// A Holder is what holds an object of a kind, which its path and the marker
// that names it follow.
type Holder int

const (
	// Alone is a kind nothing holds, a container among them: {rel}.
	Alone Holder = iota
	// InContainer is a kind a container holds: {rel.t_plain}.
	InContainer
	// InObject is a part of an object with parts: {rel.t_plain.b}.
	InObject
)

// kind is the kind of a name.
func (d *Dialect) kind(name string) (Kind, error) {
	for _, k := range d.Kinds {
		if k.Name == name {
			return k, nil
		}
	}
	return Kind{}, fmt.Errorf("the dialect has no kind %q", name)
}

// clauses are the clause markers a template may hold.
func (d *Dialect) clauses() []string {
	return append(append([]string(nil), d.IfMissing...), d.IfTaken...)
}

// template reads a statement or a setup. A value of a kind the dialect does
// not list fails, or the engine would be given the marker as text.
func (d *Dialect) template(s string) (Template, error) {
	t := ParseTemplate(s, d.clauses(), d.Values)
	if kind := t.unread(); kind != "" {
		return t, fmt.Errorf("{%s:...} is a value of a kind the dialect does not list", kind)
	}
	return t, nil
}

// A Corpus is a corpus's inputs, as the generator and the checks read them.
type Corpus struct {
	Dir string
	// Targets are the targets it answers for, in the index's order.
	Targets []Target
	// Dialect is a target's, since a release may take longer names or have
	// kinds another lacks.
	Dialect func(Target) *Dialect
	// Against names, for a target that answers part of the cases, the one it
	// is held to (Answers.Against). Such a target runs the cases as written
	// and no mutation.
	Against  map[string]string
	Fixture  []FixtureFile
	Families []*Family
	Kinds    []Representative
}

// A Representative is a row of kinds.tsv: an object with parts that stands
// for one kind of table, which the kind mutation swaps a marker's object for.
type Representative struct {
	Object   string // its path in the fixture
	Label    string
	Releases Range
}

// Load reads the inputs of the corpus in dir.
func Load(dir string, targets []Target, dialect func(Target) *Dialect) (*Corpus, error) {
	c := &Corpus{Dir: dir, Targets: targets, Dialect: dialect}
	var err error
	if c.Fixture, err = LoadFixture(dir); err != nil {
		return nil, err
	}
	if c.Families, err = LoadFamilies(dir); err != nil {
		return nil, err
	}
	err = ReadTSV(filepath.Join(dir, "kinds.tsv"), 3, func(_ int, cells []string) error {
		r, err := ParseRange(cells[2])
		c.Kinds = append(c.Kinds, Representative{Object: cells[0], Label: cells[1], Releases: r})
		return err
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// FixtureHash names the fixture a release builds, which its targets'
// answers were recorded on.
func (c *Corpus) FixtureHash(release Version) string {
	h := sha256.New()
	for _, f := range FixtureFor(c.Fixture, release) {
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00", f.Name, f.Releases, f.Text)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// FixtureScript is the fixture a release builds, as one script.
func (c *Corpus) FixtureScript(release Version) string {
	var b strings.Builder
	for _, f := range FixtureFor(c.Fixture, release) {
		b.WriteString(f.Text)
		b.WriteString("\n")
	}
	return b.String()
}
