// Package ddlcorpus records what each DDL statement of a corpus does to a
// MariaDB server's schema, on each release it answers for. The corpus lives
// in mariadb/catalog/testdata/exec, and mariadb/catalog's TestDDLCorpus
// drives this package. What every engine's corpus shares is
// enginetest/ddlcorpus.
package ddlcorpus

import (
	"fmt"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
)

// A release is one the corpus answers for: the pins.tsv row it records on,
// and the sources.tsv rows of its symbol package and of its grammar.
type release struct {
	version, role, symbols, grammar string
}

// releases are the releases the corpus answers for, oldest first.
var releases = []release{
	{"10.7.8", testcontainer.MariaDB107, "mariadb-server-core-dbgsym-10.7.8.deb", "sql_yacc-10.7.8.yy"},
	{"11.8.10", "mariadb11810", "mariadb-server-core-dbgsym-11.8.10.deb", "sql_yacc-11.8.10.yy"},
}

// profile is lower_case_table_names 0, the one the corpus records under yet.
const profile = "lctn0"

// Targets are every release and profile the corpus answers for, in the
// index's order.
var Targets = func() []ddlcorpus.Target {
	var out []ddlcorpus.Target
	for _, r := range releases {
		out = append(out, ddlcorpus.Target{Release: ddlcorpus.MustVersion(r.version), Profile: profile})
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
	return release{}, fmt.Errorf("the corpus records no MariaDB %s", v)
}

// PinRole is the pins.tsv row a release records on.
func PinRole(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.role, err
}

// Sources are the sources.tsv rows of a release's symbol package and of its
// grammar.
func Sources(v ddlcorpus.Version) (symbols, grammar string, err error) {
	r, err := releaseOf(v)
	return r.symbols, r.grammar, err
}

// SiteReleases are the releases whose source the answers' sites are held to.
func SiteReleases() []ddlcorpus.Version {
	out := make([]ddlcorpus.Version, len(releases))
	for i, r := range releases {
		out[i] = ddlcorpus.MustVersion(r.version)
	}
	return out
}

// SourceTarball is the sources.tsv row of a release's source.
func SourceTarball(v ddlcorpus.Version) string { return "mariadb-" + v.String() + ".tar.gz" }

// WaiverClasses are why a site may go unreached, the class a waiver names.
var WaiverClasses = map[string]string{
	"later":       "raised for a statement of a family the corpus does not hold yet",
	"privilege":   "refuses a user without a privilege; the corpus runs as root",
	"setting":     "needs a server setting or option no target starts with",
	"engine":      "needs a storage engine or plugin the image does not load",
	"fault":       "needs a failure: memory, I/O, a lost or corrupt file",
	"concurrency": "needs another session: a lock, a wait, a kill",
	"scope":       "raised for an object or statement outside the corpus",
	"internal":    "guards an invariant the server's own callers keep",
	"upgrade":     "needs data an older release wrote",
	"gap":         "a case could reach it; none does yet",
}

// Load reads the corpus in dir.
func Load(dir string) (*ddlcorpus.Corpus, error) {
	return ddlcorpus.Load(dir, Targets, func(ddlcorpus.Target) *ddlcorpus.Dialect { return dialect })
}

// dialect is what writing the cases has to know of MariaDB, the same on
// every release.
var dialect = &ddlcorpus.Dialect{
	Kinds: []ddlcorpus.Kind{
		{Name: "database", Missing: "db_missing", CaseFolded: true},
		{Name: "table", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "t_missing", CaseFolded: true},
		// A view the fixture holds is a table, as INFORMATION_SCHEMA lists it.
		{Name: "view", Holder: ddlcorpus.InContainer, CaseFolded: true},
		// A sequence is a table too, of one row, and shares the tables' names.
		// It has none of the columns a case names, so no kind mutation swaps
		// one in.
		{Name: "sequence", Holder: ddlcorpus.InContainer, Missing: "s_missing", CaseFolded: true},
		{Name: "trigger", Holder: ddlcorpus.InContainer, Missing: "trg_missing", CaseFolded: true},
		{Name: "procedure", Holder: ddlcorpus.InContainer, Missing: "p_missing", CaseFolded: true},
		{Name: "function", Holder: ddlcorpus.InContainer, Missing: "f_missing", CaseFolded: true},
		{Name: "package", Holder: ddlcorpus.InContainer, Missing: "pkg_missing", CaseFolded: true},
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

// algorithms are the ALGORITHM and LOCK clauses a mutation adds. NOCOPY is
// MariaDB's: in place, and no copy of the clustered index.
var algorithms = []string{"ALGORITHM=INSTANT", "ALGORITHM=NOCOPY", "ALGORITHM=INPLACE", "ALGORITHM=COPY", "LOCK=NONE", "LOCK=SHARED", "LOCK=EXCLUSIVE"}

// taken are the names a new name of a kind is written as to collide: a part
// of the case's first table of the new name's kind, or an object of its kind
// in the database it is created in. A constraint collides with a CHECK and
// with a FOREIGN KEY, and a sequence with a table and with a sequence.
func taken(objs *ddlcorpus.Objects, kind, db, table string) []string {
	first := func(xs []string) []string {
		for _, x := range xs {
			if x != "PRIMARY" {
				return []string{x}
			}
		}
		return nil
	}
	named := func(paths ...string) []string {
		var out []string
		for _, p := range paths {
			if x := objs.Get(p); x != nil {
				out = append(out, ddlcorpus.LastPart(x.Path))
			}
		}
		return out
	}
	switch kind {
	case "column", "index", "partition":
		if table == "" {
			return nil
		}
		return first(objs.Parts(table, kind))
	case "constraint":
		return named("rel.t_check.chk_b", "rel.t_child.fk_child")
	case "database":
		return []string{"rel"}
	case "sequence":
		return named(db+".t_plain", db+".s_plain")
	case "table", "view":
		if out := named(db + ".t_plain"); len(out) > 0 {
			return out
		}
		return first(objs.Named(db, "table"))
	case "trigger", "procedure", "function", "package", "event":
		return first(objs.Named(db, kind))
	}
	return nil
}
