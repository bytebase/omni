// Package ddlcorpus records what each DDL statement of a corpus does to a
// MySQL server's schema, on each release and lower_case_table_names profile
// it answers for, and holds the corpus to its checks. The corpus lives in
// mysql/catalog/testdata/exec, whose README says how it is recorded, and
// mysql/catalog's TestDDLCorpus drives this package. What every engine's
// corpus shares is enginetest/ddlcorpus.
package ddlcorpus

import (
	"fmt"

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

// Load reads the corpus in dir.
func Load(dir string) (*ddlcorpus.Corpus, error) {
	return ddlcorpus.Load(dir, Targets, func(ddlcorpus.Target) *ddlcorpus.Dialect { return dialect })
}

// dialect is what writing the cases has to know of MySQL, the same on every
// release.
var dialect = &ddlcorpus.Dialect{
	Kinds: []ddlcorpus.Kind{
		{Name: "database", Missing: "db_missing", CaseFolded: true},
		{Name: "table", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "t_missing", CaseFolded: true},
		// A view the fixture holds is a table, as INFORMATION_SCHEMA lists it.
		{Name: "view", Holder: ddlcorpus.InContainer, CaseFolded: true},
		{Name: "trigger", Holder: ddlcorpus.InContainer, Missing: "trg_missing", CaseFolded: true},
		{Name: "procedure", Holder: ddlcorpus.InContainer, Missing: "p_missing", CaseFolded: true},
		{Name: "function", Holder: ddlcorpus.InContainer, Missing: "f_missing", CaseFolded: true},
		{Name: "event", Holder: ddlcorpus.InContainer, Missing: "ev_missing", CaseFolded: true},
		{Name: "column", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "index", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "constraint", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "partition", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "subpartition", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
	},
	Container:   "database",
	ContainerID: "db",
	Home:        "rel",
	IfMissing:   []string{"IF EXISTS"},
	IfTaken:     []string{"IF NOT EXISTS", "OR REPLACE"},
	MaxName:     64, // NAME_CHAR_LEN
	Taken:       taken,
	Mutate: func(s *ddlcorpus.Subject) ([]ddlcorpus.Generated, error) {
		return ddlcorpus.AlgorithmMutations(s, algorithms)
	},
}

// algorithms are the ALGORITHM and LOCK clauses a mutation adds: whether
// the server can make the change in place, without a copy, or without
// blocking writes is what they ask.
var algorithms = []string{"ALGORITHM=INSTANT", "ALGORITHM=INPLACE", "ALGORITHM=COPY", "LOCK=NONE", "LOCK=SHARED", "LOCK=EXCLUSIVE"}

// taken are the names a new name of a kind is written as to collide: a part
// of the case's first table of the new name's kind, or an object of its kind
// in the database it is created in. A constraint collides with a CHECK and
// with a FOREIGN KEY, which MySQL names in one space each.
func taken(objs *ddlcorpus.Objects, kind, db, table string) []string {
	first := func(xs []string) []string {
		for _, x := range xs {
			if x != "PRIMARY" {
				return []string{x}
			}
		}
		return nil
	}
	switch kind {
	case "column", "index", "partition":
		if table == "" {
			return nil
		}
		return first(objs.Parts(table, kind))
	case "constraint":
		// The fixture's CHECK and FOREIGN KEY, where the release keeps the
		// CHECK (8.0.16).
		var out []string
		for _, p := range []string{"rel.t_check.chk_b", "rel.t_child.fk_child"} {
			if x := objs.Get(p); x != nil {
				out = append(out, ddlcorpus.LastPart(x.Path))
			}
		}
		return out
	case "database":
		return []string{"rel"}
	case "table", "view":
		// t_plain where the database has it: the plainest table.
		if x := objs.Get(db + ".t_plain"); x != nil {
			return []string{ddlcorpus.LastPart(x.Path)}
		}
		return first(objs.Named(db, "table"))
	case "trigger", "procedure", "function", "event":
		return first(objs.Named(db, kind))
	}
	return nil
}

// MTRVerdicts are why no case raises an error mysql-test expects of a DDL
// statement, the verdicts mtr.tsv names besides case <id>.
var MTRVerdicts = map[string]string{
	"alternative":    "the test accepts another error, which a case raises",
	"debug":          "needs a debug build's fault injection",
	"engine":         "needs a storage engine the image lacks (NDB, ...)",
	"not-ddl":        "the --error belongs to another command than the statement",
	"os":             "needs a file system or platform state",
	"out-of-scope":   "raised for an object outside the corpus",
	"plugin":         "needs a plugin or component (keyring, ...)",
	"privileges":     "needs a user without a privilege",
	"replication":    "needs replication or Group Replication",
	"server-setting": "needs a server setting or restart no target starts with",
	"session":        "needs another session",
}

// WaiverClasses are why a site may go unreached, the class a waiver names.
var WaiverClasses = map[string]string{
	"privilege":   "refuses a user without a privilege; the corpus runs as root",
	"setting":     "needs a server setting or option no target starts with",
	"engine":      "needs a storage engine, plugin or component the image lacks",
	"fault":       "needs a failure: memory, I/O, a lost or corrupt dictionary",
	"concurrency": "needs another session: a lock, a wait, a kill",
	"scope":       "raised for an object or statement outside the corpus",
	"internal":    "guards an invariant the server's own callers keep",
	"upgrade":     "needs data an older release wrote",
	"gap":         "a case could reach it; none does yet",
	"crash":       "a case reaches it, and the debug build dies there, so no trace names it",
}
