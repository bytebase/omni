package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/tidb/internal/ddlcorpus"
	tidbparser "github.com/bytebase/omni/tidb/parser"
)

// TestDDLCorpusExec holds catalog.Exec, on each release of the DDL corpus, to
// what that release did with each case: whether it took the statement, the
// error number it refused it with, and what the statement changed. Each case
// loads the fixture its release builds into a new catalog and runs its setup
// and statement on it. The catalog models one release, 8.5.5, and every
// release's cases run on it.
//
// omni.tsv and omni_changes.tsv keep both sides (enginecorpus.Judge says how,
// and what writes them). omni's result is "ok", an error number (1064 for a
// statement omni's parser refuses), "error" for a refusal with no number,
// "skip" for one Exec does not run, "panic", or "setup:" and one of those for
// a setup omni refuses, which leaves the case unjudged. A statement of the
// fixture that omni refuses is a row too, named for its file and line.
func TestDDLCorpusExec(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	eq, err := enginecorpus.ReadEquivalences(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	judge := &enginecorpus.Judge{Dir: ddlCorpus, Answers: answers, Targets: ddlcorpus.Targets, Engine: "TiDB", Name: "tidb",
		Compare: comparedDDLChanges(eq)}
	judge.Check(t, func() ([]*enginecorpus.Judged, error) {
		var out []*enginecorpus.Judged
		for _, tg := range judge.Targets {
			if _, ok := answers.On[tg.String()]; !ok {
				continue // TestDDLCorpus fails a release with no answers
			}
			j, err := judgeDDLTarget(c, judge, tg)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", tg, err)
			}
			out = append(out, j)
		}
		return out, nil
	})
}

// comparedDDLChanges is what of a statement's changes is compared: the texts
// SHOW CREATE writes, and what they leave out: a view's columns, and the
// partitions a HASH or KEY table's names. The other relations of the readout
// follow from the texts, and the catalog has no rows, ids or warnings.
func comparedDDLChanges(eq *enginecorpus.Equivalences) *enginecorpus.Comparison {
	text := []string{"text"}
	return &enginecorpus.Comparison{
		Relations: map[string][]string{
			"show create database": text, "show create placement policy": text,
			"show create table": text, "show create temporary table": text,
			"show create view": text, "show create sequence": text,
			"view columns": {"COLUMN_TYPE", "ORDINAL_POSITION"},
			"partitions":   nil,
		},
		Rewrite: func(t enginecorpus.Target, c *enginecorpus.Change) bool {
			for col, v := range c.Old {
				c.Old[col] = comparedText(eq, t, c, col, v)
			}
			for col, v := range c.New {
				c.New[col] = comparedText(eq, t, c, col, v)
			}
			return true
		},
		Refusals: true,
		Fixture:  true,
	}
}

var (
	autoIncrement = regexp.MustCompile(` AUTO_INCREMENT=[0-9]+`)
	// numberedRows are the tables of the fixture that hold rows with numbers
	// the server gave them.
	numberedRows = map[string]bool{"rel.t_ai": true, "rel.t_opts": true}
)

// comparedText is a value of a row as 8.5 writes it, which omni's catalog
// does too: as rewrites.tsv rewrites it, and a foreign key without the mark
// of one 6.5 never checks, its parent in the table's own database written
// without it, as from 8.1 on. The next number of a table that holds rows is
// left out: a server hands numbers out 30,000 at a time, and the catalog has
// no rows.
func comparedText(eq *enginecorpus.Equivalences, t enginecorpus.Target, c *enginecorpus.Change, col, v string) string {
	v = eq.Rewritten(t.Release, c.Relation, col, v)
	if c.Relation != "show create table" {
		return v
	}
	v = strings.ReplaceAll(v, " /* FOREIGN KEY INVALID */", "")
	db, _, _ := strings.Cut(c.Name, ".")
	v = strings.ReplaceAll(v, "REFERENCES `"+db+"`.", "REFERENCES ")
	if numberedRows[c.Name] {
		v = autoIncrement.ReplaceAllString(v, "")
	}
	return v
}

// judgeDDLTarget runs a release's cases on omni's catalog.
func judgeDDLTarget(c *enginecorpus.Corpus, judge *enginecorpus.Judge, tg enginecorpus.Target) (*enginecorpus.Judged, error) {
	cases, err := c.TargetCases(tg)
	if err != nil {
		return nil, err
	}
	fixture := enginecorpus.FixtureFor(c.Fixture, tg.Release)
	j := judge.Target(tg)
	base, refused := corpusCatalog(fixture)
	for stmt, v := range refused {
		j.Refused(stmt, v)
	}
	before := base.ddlReadout()
	j.Fixture(before)

	did := make([]enginecorpus.Did, len(cases))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				g := cases[i]
				cat, _ := corpusCatalog(fixture)
				read := before
				if !j.Reads(g.ID) {
					read = nil
				}
				did[i] = judge.Run(judgedCatalog{cat}, g.Setup, g.Statement, read)
			}
		}()
	}
	for i := range cases {
		next <- i
	}
	close(next)
	wg.Wait()
	for i, g := range cases {
		j.Case(g.ID, did[i])
	}
	return j, nil
}

// corpusCatalog is a catalog that holds the fixture, and omni's verdict on
// each statement of it that omni refuses, by file and line. The server has no
// TiFlash node.
func corpusCatalog(fixture []enginecorpus.FixtureFile) (*Catalog, map[string]string) {
	c := New()
	c.SetTiFlashServerCount(0)
	refused := map[string]string{}
	for _, f := range fixture {
		res, err := c.Exec(f.Text, &ExecOptions{ContinueOnError: true})
		if err != nil {
			refused[f.Name] = errorVerdict(err)
			continue
		}
		for _, x := range res {
			if x.Error != nil {
				refused[fmt.Sprintf("%s:%d", f.Name, x.Line)] = errorVerdict(x.Error)
			}
		}
	}
	return c, refused
}

// A judgedCatalog is the catalog a case runs on.
type judgedCatalog struct{ c *Catalog }

func (j judgedCatalog) Read() *enginecorpus.Snapshot { return j.c.ddlReadout() }

// Exec is omni's verdict on sql: the first statement Exec refuses, else
// "skip" when it runs none of them, else "ok".
func (j judgedCatalog) Exec(sql string) (v string) {
	defer func() {
		if recover() != nil {
			v = "panic"
		}
	}()
	res, err := j.c.Exec(sql, nil)
	if err != nil {
		return errorVerdict(err)
	}
	ran := false
	for _, x := range res {
		if x.Error != nil {
			return errorVerdict(x.Error)
		}
		ran = ran || !x.Skipped
	}
	if !ran {
		return "skip"
	}
	return "ok"
}

func errorVerdict(err error) string {
	var refusal *Error
	var syntax *tidbparser.ParseError
	switch {
	case errors.As(err, &refusal) && refusal.Code > 0:
		return strconv.Itoa(refusal.Code)
	case errors.As(err, &syntax):
		if syntax.Code > 0 {
			return strconv.Itoa(syntax.Code)
		}
		return strconv.Itoa(ErrSyntax)
	default:
		return "error"
	}
}

// ddlReadout is the catalog's state in the relations comparedDDLChanges
// compares, as the corpus's readout names them.
func (c *Catalog) ddlReadout() *enginecorpus.Snapshot {
	s := enginecorpus.NewSnapshot()
	add := func(relation, name string, cols map[string]string) {
		// Two rows of one name are the catalog's fault, and one of them shows.
		_ = s.Add(relation, name, &enginecorpus.Row{Name: name, Cols: cols})
	}
	addText := func(relation, name, text string) { add(relation, name, map[string]string{"text": text}) }
	for _, p := range c.placementPolicies {
		addText("show create placement policy", p.Name, policyText(p))
	}
	for _, db := range c.Databases() {
		addText("show create database", db.Name, databaseText(db))
		for _, t := range db.Tables {
			name := db.Name + "." + t.Name
			addText("show create table", name, showCreateTable(t))
			if t.Partitioning != nil {
				for _, p := range t.Partitioning.Partitions {
					add("partitions", name+"."+p.Name, nil)
				}
			}
		}
		for _, t := range db.TempTables {
			addText("show create temporary table", db.Name+"."+t.Name, showCreateTable(t))
		}
		for _, q := range db.Sequences {
			addText("show create sequence", db.Name+"."+q.Name, c.ShowCreateSequence(db.Name, q.Name))
		}
		for _, v := range db.Views {
			name := db.Name + "." + v.Name
			addText("show create view", name, c.ShowCreateView(db.Name, v.Name))
			for _, col := range c.viewColumnsToProto(db, v) {
				add("view columns", name+"."+col.Name, map[string]string{"COLUMN_TYPE": col.Type, "ORDINAL_POSITION": strconv.Itoa(int(col.Position))})
			}
		}
	}
	return s
}

// databaseText is what SHOW CREATE DATABASE writes
// (constructResultOfShowCreateDatabase in pkg/executor/show.go).
func databaseText(db *Database) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE DATABASE %s", quoteIdent(db.Name))
	charset := toLower(db.Charset)
	if charset == "" {
		charset = "utf8mb4"
	}
	fmt.Fprintf(&b, " /*!40100 DEFAULT CHARACTER SET %s ", charset)
	if coll := toLower(db.Collation); coll != "" && coll != defaultCollationForCharset[charset] {
		fmt.Fprintf(&b, "COLLATE %s ", coll)
	}
	b.WriteString("*/")
	if db.PlacementPolicy != "" {
		fmt.Fprintf(&b, " /*T![placement] PLACEMENT POLICY=%s */", quoteIdent(db.PlacementPolicy))
	}
	return b.String()
}

// policyText is what SHOW CREATE PLACEMENT POLICY writes: the options that
// are set, in TiDB's order (PlacementSettings.String in
// pkg/meta/model/placement.go).
func policyText(p *PlacementPolicy) string {
	order := []string{"PRIMARY_REGION", "REGIONS", "SCHEDULE", "CONSTRAINTS", "LEADER_CONSTRAINTS", "VOTERS", "VOTER_CONSTRAINTS",
		"FOLLOWERS", "FOLLOWER_CONSTRAINTS", "LEARNERS", "LEARNER_CONSTRAINTS", "SURVIVAL_PREFERENCES"}
	set := map[string]string{}
	for _, o := range p.Options {
		if o.IsInt {
			set[o.Name] = strconv.FormatUint(o.IntValue, 10)
		} else {
			set[o.Name] = `"` + o.Value + `"`
		}
	}
	text := "CREATE PLACEMENT POLICY " + quoteIdent(p.Name)
	for _, name := range order {
		if v, ok := set[name]; ok && v != "0" && v != `""` {
			text += " " + name + "=" + v
		}
	}
	return text
}
