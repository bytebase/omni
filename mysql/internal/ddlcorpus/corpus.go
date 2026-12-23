// Package ddlcorpus records what each DDL statement of a corpus does to a
// MySQL server's schema, on each release and lower_case_table_names profile
// it answers for, and holds the corpus to its checks. The corpus lives in
// mysql/catalog/testdata/exec, whose README says how it is recorded, and
// mysql/catalog's TestDDLCorpus drives this package. What every engine's
// corpus shares is enginetest/ddlcorpus.
package ddlcorpus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// Profiles are the lower_case_table_names settings a release records
// under. A server reports the value it runs with, and that value alone
// decides how names behave: 2 is forced to 0 on a case-sensitive file
// system, and 0 refuses to start on a case-insensitive one.
var Profiles = []string{"lctn0", "lctn1", "lctn2"}

// LowerCaseTableNames is a profile's setting.
func LowerCaseTableNames(profile string) (int, error) {
	for i, p := range Profiles {
		if p == profile {
			return i, nil
		}
	}
	return 0, fmt.Errorf("profile %q: want one of %v", profile, Profiles)
}

// A release is one the corpus answers for: the pins.tsv row it records
// on, the sources.tsv rows of the package that holds its debug build ("" when
// the image has the build) and of its grammar, and the profiles it records
// under. A boundary release is an 8.0 minor where a sweep of every minor saw
// an answer change: it records the answers alone, with no debug build, so
// its answers name no sites and it has no forms.
type release struct {
	version  string
	role     string
	debug    string
	grammar  string
	profiles []string
	boundary bool
}

// releases are the releases the corpus answers for, oldest first: one of
// each series Bytebase meets, 5.7's first that Docker still serves and its
// last, and the 8.0 minors before 8.0.46 whose written cases answered
// otherwise than the minor before them, in a sweep of 8.0.11 to 8.0.46
// (README.md, "Releases"). 8.0.42 answers as 8.0.46 does, and 8.0.15, 8.0.25
// and 8.0.34 to 8.0.40 as the minor before them.
var releases = []release{
	{"5.7.16", testcontainer.MySQL57, "", "sql_yacc-5.7.16.yy", Profiles, false},
	{"5.7.44", "mysql5744", "mysql-community-server-5.7.44.rpm", "sql_yacc-5.7.44.yy", Profiles, false},
	{"8.0.11", "mysql8011", "", "", boundaryProfiles, true},
	{"8.0.12", "mysql8012", "", "", boundaryProfiles, true},
	{"8.0.13", "mysql8013", "", "", boundaryProfiles, true},
	{"8.0.14", "mysql8014", "", "", boundaryProfiles, true},
	{"8.0.16", "mysql8016", "", "", boundaryProfiles, true},
	{"8.0.17", "mysql8017", "", "", boundaryProfiles, true},
	{"8.0.18", "mysql8018", "", "", boundaryProfiles, true},
	{"8.0.19", "mysql8019", "", "", boundaryProfiles, true},
	{"8.0.20", "mysql8020", "", "", boundaryProfiles, true},
	{"8.0.21", "mysql8021", "", "", boundaryProfiles, true},
	{"8.0.22", "mysql8022", "", "", boundaryProfiles, true},
	{"8.0.23", "mysql8023", "", "", boundaryProfiles, true},
	{"8.0.24", "mysql8024", "", "", boundaryProfiles, true},
	{"8.0.26", "mysql8026", "", "", boundaryProfiles, true},
	{"8.0.27", "mysql8027", "", "", boundaryProfiles, true},
	{"8.0.28", "mysql8028", "", "", boundaryProfiles, true},
	{"8.0.29", "mysql8029", "", "", boundaryProfiles, true},
	{"8.0.30", "mysql8030", "", "", boundaryProfiles, true},
	{"8.0.31", "mysql8031", "", "", boundaryProfiles, true},
	{"8.0.32", "mysql8032", "", "", boundaryProfiles, true},
	{"8.0.33", "mysql8033", "", "", boundaryProfiles, true},
	{"8.0.41", "mysql8041", "", "", boundaryProfiles, true},
	{"8.0.46", testcontainer.Default, "mysql-community-server-debug-8.0.46.rpm", "sql_yacc.yy", Profiles, false},
	{"8.4.13", testcontainer.MySQL84, "mysql-community-server-debug-8.4.13.rpm", "sql_yacc-8.4.13.yy", Profiles, false},
	{"9.7.4", "mysql97", "mysql-community-server-debug-9.7.4.rpm", "sql_yacc-9.7.4.yy", Profiles, false},
}

// boundaryProfiles are the profiles a boundary release records under.
var boundaryProfiles = []string{"lctn0"}

// Targets are every release and profile the corpus answers for, in the
// index's order.
var Targets = func() []ddlcorpus.Target {
	var out []ddlcorpus.Target
	for _, r := range releases {
		for _, p := range r.profiles {
			out = append(out, ddlcorpus.Target{Release: ddlcorpus.MustVersion(r.version), Profile: p})
		}
	}
	return out
}()

// TargetNames are the targets' names.
func TargetNames() []string {
	out := make([]string, len(Targets))
	for i, t := range Targets {
		out[i] = t.String()
	}
	return out
}

func releaseOf(v ddlcorpus.Version) (release, error) {
	for _, r := range releases {
		if r.version == v.String() {
			return r, nil
		}
	}
	return release{}, fmt.Errorf("the corpus records no MySQL %s", v)
}

// PinRole is the pins.tsv row a release records on.
func PinRole(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.role, err
}

// DebugPackage is the sources.tsv row of the package that holds a release's
// debug build, or "" when its image holds the build.
func DebugPackage(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.debug, err
}

// Boundary says a release records its answers alone (release.boundary).
func Boundary(v ddlcorpus.Version) (bool, error) {
	r, err := releaseOf(v)
	return r.boundary, err
}

// GrammarSource is the sources.tsv row of a release's grammar, which the
// forms its cases reached are held to.
func GrammarSource(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.grammar, err
}

// SiteReleases are the releases whose source the sites check reads: those
// with a grammar in sources.tsv, whose debug builds name each refusal's
// site.
func SiteReleases() []ddlcorpus.Version {
	var out []ddlcorpus.Version
	for _, r := range releases {
		if r.grammar != "" {
			out = append(out, ddlcorpus.MustVersion(r.version))
		}
	}
	return out
}

// Clauses are the clause markers a template may hold.
var Clauses = []string{"IF EXISTS", "IF NOT EXISTS", "OR REPLACE"}

// A Corpus is the corpus's inputs.
type Corpus struct {
	Dir      string
	Fixture  []ddlcorpus.FixtureFile
	Families []*ddlcorpus.Family
	Kinds    []Kind
}

// A Kind is a representative of a kind of table: an object the kind
// mutation swaps a marker's table for.
type Kind struct {
	Object   string // its path in the fixture
	Label    string
	Releases ddlcorpus.Range
}

// Load reads the corpus in dir.
func Load(dir string) (*Corpus, error) {
	c := &Corpus{Dir: dir}
	var err error
	if c.Fixture, err = ddlcorpus.LoadFixture(dir); err != nil {
		return nil, err
	}
	if c.Families, err = ddlcorpus.LoadFamilies(dir); err != nil {
		return nil, err
	}
	err = ddlcorpus.ReadTSV(filepath.Join(dir, "kinds.tsv"), 3, func(_ int, cells []string) error {
		r, err := ddlcorpus.ParseRange(cells[2])
		c.Kinds = append(c.Kinds, Kind{Object: cells[0], Label: cells[1], Releases: r})
		return err
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// FixtureHash names the fixture a release builds, which its targets'
// answers were recorded on.
func (c *Corpus) FixtureHash(release ddlcorpus.Version) string {
	h := sha256.New()
	for _, f := range ddlcorpus.FixtureFor(c.Fixture, release) {
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00", f.Name, f.Releases, f.Text)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// FixtureScript is the fixture a release builds, as one script.
func (c *Corpus) FixtureScript(release ddlcorpus.Version) string {
	var b strings.Builder
	for _, f := range ddlcorpus.FixtureFor(c.Fixture, release) {
		b.WriteString(f.Text)
		b.WriteString("\n")
	}
	return b.String()
}
