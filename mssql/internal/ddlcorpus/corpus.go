// Package ddlcorpus records what each DDL statement of a corpus does to a SQL
// Server database's schema, on each release and collation it answers for, and
// holds the corpus to its checks. The corpus lives in
// mssql/catalog/testdata/exec, and mssql/catalog's TestDDLCorpus drives this
// package. What every engine's corpus shares is enginetest/ddlcorpus, and the
// design is docs/specs/2026-12-24-mssql-ddl-behavior-across-releases-design.md.
package ddlcorpus

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mssql/parser"
)

// collations are the profiles a release records under: the collation of the
// database, which decides how the names in it compare. cs differs from ci,
// the images' default, in letter case alone.
var collations = map[string]string{
	"ci": "SQL_Latin1_General_CP1_CI_AS",
	"cs": "SQL_Latin1_General_CP1_CS_AS",
}

// Collation is a profile's.
func Collation(profile string) (string, error) {
	c, ok := collations[profile]
	if !ok {
		return "", fmt.Errorf("profile %q: want ci or cs", profile)
	}
	return c, nil
}

// A release is one the corpus answers for: the pins.tsv row it records on and
// the ScriptDOM parser that reads its statements' forms.
type release struct {
	version string
	role    string
	parser  int
}

var releases = []release{
	{"2019", "ddl2019", 150},
	{"2022", "ddl2022", 160},
	{"2025", "ddl2025", 170},
}

// Targets are every release and profile the corpus answers for, in the
// index's order.
var Targets = func() []ddlcorpus.Target {
	var out []ddlcorpus.Target
	for _, r := range releases {
		for _, p := range []string{"ci", "cs"} {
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
	return release{}, fmt.Errorf("the corpus records no SQL Server %s", v)
}

// PinRole is the pins.tsv row a release records on.
func PinRole(v ddlcorpus.Version) (string, error) {
	r, err := releaseOf(v)
	return r.role, err
}

// A Corpus is the shared one with the elements its statements hold.
type Corpus struct {
	*ddlcorpus.Corpus
	written *elementsWritten
}

// Load reads the corpus in dir.
func Load(dir string) (*Corpus, error) {
	elements, err := loadElements(dir)
	if err != nil {
		return nil, err
	}
	written := &elementsWritten{of: map[string][]string{}}
	d := *dialect
	d.Mutate = func(s *ddlcorpus.Subject) ([]ddlcorpus.Generated, error) {
		out, err := transplants(&d, elements, s)
		if err != nil {
			return nil, err
		}
		written.add(out)
		for _, g := range append([]ddlcorpus.Generated{s.Written}, out...) {
			if NeedsTwin(g.Statement) {
				g.ID, g.Intent, g.Mutation, g.Mode = g.ID+"/"+autocommit, "", true, autocommit
				out = append(out, g)
			}
		}
		return out, nil
	}
	c, err := ddlcorpus.Load(dir, Targets, func(ddlcorpus.Target) *ddlcorpus.Dialect { return &d })
	if err != nil {
		return nil, err
	}
	return &Corpus{Corpus: c, written: written}, nil
}

// dialect is what writing the cases has to know of SQL Server, the same on
// every release, but for Mutate, which Load gives the corpus's elements.
var dialect = &ddlcorpus.Dialect{
	Kinds: []ddlcorpus.Kind{
		{Name: "schema", Missing: "s_missing", CaseFolded: true},
		{Name: "partition_function", Missing: "pf_missing", CaseFolded: true},
		{Name: "partition_scheme", Missing: "ps_missing", CaseFolded: true},
		{Name: "table", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "t_missing", CaseFolded: true},
		{Name: "view", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "v_missing", CaseFolded: true},
		{Name: "procedure", Holder: ddlcorpus.InContainer, Missing: "p_missing", CaseFolded: true},
		{Name: "function", Holder: ddlcorpus.InContainer, Missing: "f_missing", CaseFolded: true},
		{Name: "trigger", Holder: ddlcorpus.InContainer, Missing: "tr_missing", CaseFolded: true},
		{Name: "sequence", Holder: ddlcorpus.InContainer, Missing: "sq_missing", CaseFolded: true},
		{Name: "synonym", Holder: ddlcorpus.InContainer, Missing: "sy_missing", CaseFolded: true},
		{Name: "default", Holder: ddlcorpus.InContainer, Missing: "d_missing", CaseFolded: true},
		{Name: "rule", Holder: ddlcorpus.InContainer, Missing: "r_missing", CaseFolded: true},
		{Name: "type", Holder: ddlcorpus.InContainer, HasParts: true, Missing: "ty_missing", CaseFolded: true},
		{Name: "xml_schema_collection", Holder: ddlcorpus.InContainer, Missing: "xs_missing", CaseFolded: true},
		// A constraint and a trigger are objects of the schema too, but
		// ALTER TABLE names them as parts of their table.
		{Name: "column", Holder: ddlcorpus.InObject, Missing: "zz_missing", CaseFolded: true},
		{Name: "constraint", Holder: ddlcorpus.InObject, Missing: "zz_missing", CaseFolded: true},
		{Name: "index", Holder: ddlcorpus.InObject, Missing: "zz_missing", CaseFolded: true},
		{Name: "statistics", Holder: ddlcorpus.InObject, Missing: "zz_missing", CaseFolded: true},
		{Name: "table_trigger", Holder: ddlcorpus.InObject, Missing: "zz_missing", CaseFolded: true},
	},
	Container:   "schema",
	ContainerID: "schema",
	Home:        "dbo",
	IfMissing:   []string{"IF EXISTS"},
	IfTaken:     []string{"OR ALTER"},
	MaxName:     128, // sysname
	Values:      valueKinds,
	Taken:       taken,
	SplitSetup:  SplitBatches,
}

// taken are the names a new name of a kind is written as to collide: a part of
// the case's first table, or an object of the schema it is created in, whose
// objects share one space of names, constraints among them.
func taken(objs *ddlcorpus.Objects, kind, schema, table string) []string {
	have := func(names ...string) []string {
		var out []string
		for _, n := range names {
			if x := objs.Get(schema + "." + n); x != nil {
				out = append(out, n)
			}
		}
		return out
	}
	switch kind {
	case "column", "index", "statistics":
		if parts := objs.Parts(table, kind); table != "" && len(parts) > 0 {
			return parts[:1]
		}
	case "constraint":
		out := have("v")
		if parts := objs.Parts(table, kind); table != "" && len(parts) > 0 {
			return append(parts[:1:1], out...)
		}
		return out
	case "schema":
		return []string{"s2"}
	case "partition_function":
		return []string{"pf"}
	case "partition_scheme":
		return []string{"ps"}
	case "table", "view", "procedure", "function", "trigger", "sequence", "synonym", "default", "rule":
		return have("plain", "v")
	case "type":
		return have("ty", "tt")
	case "xml_schema_collection":
		return have("xs")
	}
	return nil
}

// autocommit is the Mode of a case's twin, which runs the same statement
// outside a transaction, where its text says it may answer otherwise there.
const autocommit = "autocommit"

// words are a statement's unquoted words, in upper case, each other token as
// it is written.
func words(sql string) []string {
	var out []string
	for _, tok := range parser.Tokenize(sql) {
		w := sql[tok.Loc:min(tok.End, len(sql))]
		if w != "" && !strings.ContainsAny(w[:1], `'"[`) {
			w = strings.ToUpper(w)
		}
		out = append(out, w)
	}
	return out
}

// NeedsTwin reports whether a statement may answer otherwise outside a
// transaction: a batch of several statements, a DROP of several objects and a
// CREATE SCHEMA with statements in it keep what ran before the refusal there,
// and a transaction refuses an operation that is online, resumable, on the
// database itself, on a memory-optimized object or on a vector index. SELECT
// INTO and CREATE TABLE AS SELECT make their table before they read the rows,
// and leave it where a row is refused; what goes into the second database runs
// in a transaction alone, since the workers share it.
func NeedsTwin(sql string) bool {
	if severalStatements(sql) {
		return true
	}
	ws := words(sql)
	if len(ws) == 0 {
		return false
	}
	resumed := len(ws) > 2 && ws[0] == "ALTER" && ws[1] == "INDEX" &&
		slices.ContainsFunc(ws, func(w string) bool { return w == "RESUME" || w == "PAUSE" || w == "ABORT" })
	alone := func(w string) bool {
		return w == "ONLINE" || w == "RESUMABLE" || w == "MEMORY_OPTIMIZED" || w == "NATIVE_COMPILATION"
	}
	// CREATE SCHEMA runs statements of its own.
	holds := len(ws) > 2 && ws[0] == "CREATE" && ws[1] == "SCHEMA" && slices.ContainsFunc(ws[2:], func(w string) bool {
		return w == "CREATE" || w == "GRANT" || w == "REVOKE" || w == "DENY"
	})
	if slices.ContainsFunc(ws, alone) || resumed || holds || isAlterDatabase(ws) || createsVectorIndex(ws) {
		return true
	}
	for i := range ws[1:] {
		if ws[0] == "CREATE" && ws[1] == "TABLE" && ws[i] == "AS" && ws[i+1] == "SELECT" {
			return true
		}
	}
	if into := slices.Index(ws, "INTO"); into > 0 && (ws[0] == "SELECT" || ws[0] == "WITH") {
		return into+1 < len(ws) && ws[into+1] != "OTHER"
	}
	if ws[0] != "DROP" {
		return false
	}
	depth := 0
	for _, w := range ws {
		switch w {
		case "(":
			depth++
		case ")":
			depth--
		case ",":
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

func severalStatements(sql string) bool {
	n := 0
	for _, seg := range parser.Split(sql) {
		if !seg.Empty {
			n++
		}
	}
	return n > 1
}

func isAlterDatabase(ws []string) bool {
	return len(ws) > 2 && ws[0] == "ALTER" && ws[1] == "DATABASE"
}

// outsideOnly reports whether a transaction refuses a setup's batch.
func outsideOnly(sql string) bool {
	ws := words(sql)
	return isAlterDatabase(ws) || createsVectorIndex(ws)
}

func createsVectorIndex(ws []string) bool {
	return len(ws) > 2 && ws[0] == "CREATE" && ws[1] == "VECTOR" && ws[2] == "INDEX"
}

func updatesStatistics(ws []string) bool {
	for i, w := range ws {
		if w == "STATISTICS" && i > 0 && ws[i-1] == "UPDATE" || w == "SP_AUTOSTATS" || w == "SP_UPDATESTATS" {
			return true
		}
	}
	return false
}

// SplitBatches splits a setup into its batches at each word GO that stands
// between them: a cell is one line, and a GO in a string or in brackets is
// part of a batch.
func SplitBatches(setup string) []string {
	var out []string
	start := 0
	add := func(end int) {
		if s := strings.TrimSpace(setup[start:end]); s != "" {
			out = append(out, s)
		}
	}
	for _, tok := range parser.Tokenize(setup) {
		if strings.EqualFold(setup[tok.Loc:min(tok.End, len(setup))], "GO") {
			add(tok.Loc)
			start = tok.End
		}
	}
	add(len(setup))
	return out
}
