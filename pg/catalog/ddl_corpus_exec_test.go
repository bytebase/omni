package catalog

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/pg/internal/ddlcorpus"
	"github.com/bytebase/omni/pg/parser"
)

// TestDDLCorpusExec holds catalog.Exec, on each release from 12 to 18, to
// what that release did with each case of the DDL corpus: whether it took
// the statement, the SQLSTATE it refused it with, and, where both take it,
// the rows the statement added and removed (ddl_corpus_changes_test.go). Each
// release loads the fixture into NewWithVersion(release) with the
// recording's roles, and runs each case's setup and statement on a clone of
// it, as the recording ran them on a clone of the fixture database.
//
// omni.tsv and omni_changes.tsv keep both sides (enginecorpus.Judge says
// how, and what writes them). omni's result is "ok", a SQLSTATE, among them
// one omni's parser carries for what the grammar refuses in an action,
// "syntax" for a statement omni's parser refuses as a syntax error, which
// agrees with 42601, "error" for a refusal with no SQLSTATE, "skip" for one
// Exec does not run, "panic", or "setup:" and one of those for a setup omni
// refuses, which leaves the case unjudged. A statement of the fixture that
// omni refuses is a row too, named for its file and line.
func TestDDLCorpusExec(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := ddlcorpus.ReadAnswers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	judge := &enginecorpus.Judge{Dir: ddlCorpus, Answers: answers.Answers, Engine: "PostgreSQL", Name: "postgres", Side: "pg",
		Agrees:  func(engine, omni string) bool { return engine == "42601" && omni == "syntax" },
		Compare: comparedChanges}
	for _, r := range ddlcorpus.Releases {
		judge.Targets = append(judge.Targets, enginecorpus.Target{Release: enginecorpus.MustVersion(strconv.Itoa(r))})
	}
	judge.Check(t, func() ([]*enginecorpus.Judged, error) {
		// Each release runs on its own catalogs, so the releases run at once.
		judged := make([]*enginecorpus.Judged, len(judge.Targets))
		errs := make([]error, len(judge.Targets))
		var wg sync.WaitGroup
		for i, r := range ddlcorpus.Releases {
			judged[i] = judge.Target(judge.Targets[i])
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = judgeRelease(c, judge, judged[i], r)
			}()
		}
		wg.Wait()
		return judged, errors.Join(errs...)
	})
}

// judgeRelease runs the corpus on a catalog of release r, and adds to j what
// omni does with each case and each statement of the fixture it refuses.
func judgeRelease(c *ddlcorpus.Corpus, judge *enginecorpus.Judge, j *enginecorpus.Judged, r int) error {
	objs, err := ddlcorpus.ReadObjects(ddlcorpus.ObjectsPath(ddlCorpus, r))
	if err != nil {
		return err
	}
	cases, err := c.Generate(r, objs)
	if err != nil {
		return err
	}
	base := NewWithVersion(Version(r))
	// Each case runs in a clone database of the fixture, which no case
	// names: a name qualified with any database the cases write is another
	// database's.
	base.databaseName = "ddl_corpus_clone"
	if v := (judgedCatalog{base}).Exec(ddlcorpus.Roles); v != "ok" {
		return fmt.Errorf("PostgreSQL %d: omni refuses the fixture's roles: %s", r, v)
	}
	for _, f := range c.FixtureFor(r) {
		res, err := base.Exec(f.Text, &ExecOptions{ContinueOnError: true})
		if err != nil {
			return fmt.Errorf("PostgreSQL %d: fixture %s: %w", r, f.Name, err)
		}
		for _, x := range res {
			if x.Error != nil {
				j.Refused(fmt.Sprintf("%s:%d", f.Name, x.Line), errorVerdict(x.Error))
			}
		}
	}
	fixture := base.changeReadout()
	for _, g := range cases {
		var before *enginecorpus.Snapshot
		if j.Reads(g.ID) {
			before = fixture
		}
		j.Case(g.ID, judge.Run(judgedCatalog{base.Clone()}, g.Setup, g.Statement, before))
	}
	return nil
}

// A judgedCatalog is the catalog a case runs on.
type judgedCatalog struct{ c *Catalog }

func (j judgedCatalog) Read() *enginecorpus.Snapshot { return j.c.changeReadout() }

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
	var ce *Error
	var pe *parser.ParseError
	switch {
	case errors.As(err, &ce):
		return ce.Code
	case errors.As(err, &pe) && pe.Code != "" && pe.Code != "42601":
		// gram.y refuses some statements it parsed, in its actions, with
		// another SQLSTATE (MATCH PARTIAL's 0A000), and omni's parser
		// carries that code, as TestSimulation reads it.
		return pe.Code
	case errors.As(err, &pe):
		return "syntax"
	default:
		return "error"
	}
}
