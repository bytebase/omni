// Package ddlcorpus records what each DDL statement of a corpus does to a
// TiDB server's schema, on each release it answers for, and holds the corpus
// to its checks. The corpus lives in tidb/catalog/testdata/exec, whose README
// says how it is recorded, and tidb/catalog's TestDDLCorpus drives this
// package. What every engine's corpus shares is enginetest/ddlcorpus.
package ddlcorpus

import (
	"fmt"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// A release is one the corpus answers for: the pins.tsv row it records on,
// the sources.tsv row of its source tarball, and where that tarball holds the
// parser, a Go module of its own.
type release struct {
	version string
	role    string
	source  string
	parser  string
}

// releases are the releases the corpus answers for, oldest first: the last
// patch of each long-term line it covers.
var releases = []release{
	{"6.5.12", "tidb6512", "tidb-6.5.12.tar.gz", "parser"},
	{"7.1.6", "tidb716", "tidb-7.1.6.tar.gz", "parser"},
	{"7.5.8", "tidb758", "tidb-7.5.8.tar.gz", "pkg/parser"},
	{"8.1.2", "tidb812", "tidb-8.1.2.tar.gz", "pkg/parser"},
	{"8.5.8", "tidb858", "tidb-8.5.8.tar.gz", "pkg/parser"},
}

// Targets are the releases, as the shared layer names what a recording
// answers for, in the index's order. A TiDB release has one profile: nothing
// a server starts with changes its DDL as MySQL's lower_case_table_names does.
var Targets = func() []ddlcorpus.Target {
	out := make([]ddlcorpus.Target, len(releases))
	for i, r := range releases {
		out[i] = ddlcorpus.Target{Release: ddlcorpus.MustVersion(r.version)}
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
	return release{}, fmt.Errorf("the corpus records no TiDB %s", v)
}

// PinRole is the pins.tsv row a release records on.
func PinRole(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.role, err
}

// Source is the sources.tsv row of a release's source tarball.
func Source(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.source, err
}

// Grammar is the sources.tsv row of a release's parser.y.
func Grammar(v ddlcorpus.Version) string { return "tidb-parser-" + v.String() + ".y" }

// ITestVerdicts are why no case raises an error TiDB's integration tests
// expect of a DDL statement, the verdicts itests.tsv names besides case <id>.
var ITestVerdicts = map[string]string{
	"out-of-scope": "raised for a setting of the cluster outside the corpus",
	"privileges":   "needs a user without a privilege",
}

// Load reads the corpus in dir.
func Load(dir string) (*ddlcorpus.Corpus, error) {
	return ddlcorpus.Load(dir, Targets, func(ddlcorpus.Target) *ddlcorpus.Dialect { return dialect })
}

// dialect is what writing the cases has to know of TiDB, the same on every
// release.
var dialect = &ddlcorpus.Dialect{
	Kinds: []ddlcorpus.Kind{
		{Name: "database", Missing: "db_missing", CaseFolded: true},
		{Name: "policy", Missing: "pol_missing", CaseFolded: true},
		{Name: "table", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "t_missing", CaseFolded: true},
		// A view the fixture holds is a table, as INFORMATION_SCHEMA lists it.
		{Name: "view", Holder: ddlcorpus.InContainer, CaseFolded: true},
		{Name: "sequence", Holder: ddlcorpus.InContainer, Missing: "seq_missing", CaseFolded: true},
		{Name: "column", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "index", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "constraint", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
		{Name: "partition", Holder: ddlcorpus.InObject, Missing: "zz_missing"},
	},
	Container:   "database",
	ContainerID: "db",
	Home:        "rel",
	IfMissing:   []string{"IF EXISTS"},
	IfTaken:     []string{"IF NOT EXISTS", "OR REPLACE"},
	MaxName:     64, // mysql.MaxTableNameLength and its like, pkg/parser/mysql/const.go
	Taken:       taken,
	Mutate: func(s *ddlcorpus.Subject) ([]ddlcorpus.Generated, error) {
		return ddlcorpus.AlgorithmMutations(s, algorithms)
	},
}

// algorithms are the ALGORITHM clauses a mutation adds, which TiDB holds to
// the algorithm it would use. LOCK is not among them: TiDB parses it and
// reads it nowhere.
var algorithms = []string{"ALGORITHM=INSTANT", "ALGORITHM=INPLACE", "ALGORITHM=COPY"}

// taken are the names a new name of a kind is written as to collide: a part
// of the case's first table of the new name's kind, or an object that stands
// in its way in the database it is created in. Tables, views and sequences
// share one space of names.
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
		if x := objs.Get("rel.t_child.fk_child"); x != nil {
			return []string{ddlcorpus.LastPart(x.Path)}
		}
	case "database":
		return []string{"rel"}
	case "policy":
		return first(objs.Named("", "policy"))
	case "table", "view", "sequence":
		// t_plain where the database has it: the plainest table.
		if x := objs.Get(db + ".t_plain"); x != nil {
			return []string{ddlcorpus.LastPart(x.Path)}
		}
		return first(objs.Named(db, "table"))
	}
	return nil
}
