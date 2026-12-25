package catalog

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/ddlcorpus"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// TestDDLCorpusExec holds catalog.Exec, on each target of the DDL corpus, to
// what that target did with each case: whether it took the statement, the
// error number it refused it with, and, where both take it, the rows the
// statement changed (ddl_corpus_changes_test.go). Each case loads the
// fixture its release builds into a new catalog of the version that release
// is judged at and the profile's lower_case_table_names (execConfigOf), and
// runs the case's setup and statement on it, as the recording ran them on a
// fixture built again for the case.
//
// omni.tsv and omni_changes.tsv keep both sides (enginecorpus.Judge says
// how, and what writes them). omni's result is "ok", an error number (1064
// for a statement omni's parser refuses, as TestSimulation reads it),
// "error" for a refusal with no number, "skip" for one Exec does not run,
// "panic", or "setup:" and one of those for a setup omni refuses, which
// leaves the case unjudged. A statement of the fixture that omni refuses is
// a row too, named for its file and line.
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
	judge := &enginecorpus.Judge{Dir: ddlCorpus, Answers: answers, Targets: ddlcorpus.Targets, Engine: "MySQL", Name: "mysql",
		Compare: comparedChanges(eq)}
	judge.Check(t, func() ([]*enginecorpus.Judged, error) { return judgeCorpus(c, judge) })
}

// An execConfig is the catalog a target's cases run on: the version it is
// judged at, its profile's lower_case_table_names and the fixture its
// release builds.
type execConfig struct {
	version             Version
	lowerCaseTableNames int
	fixture             string // the fixture's hash
}

// execConfigOf is the catalog a target's cases run on. The catalog has no
// version older than 8.0, which judges 5.7, nor newer than 8.4, which judges
// 9.7.
func execConfigOf(c *enginecorpus.Corpus, tg enginecorpus.Target) (execConfig, error) {
	v := MySQL80
	if tg.Release.Compare(enginecorpus.MustVersion("8.4")) >= 0 {
		v = MySQL84
	}
	lctn, err := ddlcorpus.LowerCaseTableNames(tg.Profile)
	return execConfig{version: v, lowerCaseTableNames: lctn, fixture: c.FixtureHash(tg.Release)}, err
}

// An execRun is one case as omni runs it: a statement after a setup, on a
// catalog. Targets that run a case alike share its verdict.
type execRun struct {
	config    execConfig
	setup     string // the setup statements, joined by NUL
	statement string
}

// judgeCorpus returns what omni does with each target's cases, and with each
// statement of its fixture it refuses.
func judgeCorpus(c *enginecorpus.Corpus, judge *enginecorpus.Judge) ([]*enginecorpus.Judged, error) {
	fixtures := map[string][]enginecorpus.FixtureFile{}
	runOf := map[string]map[string]execRun{}
	var runs []execRun
	seen := map[execRun]bool{}
	reads := map[execRun]bool{} // a run whose changes some target compares
	for _, tg := range ddlcorpus.Targets {
		cases, err := c.TargetCases(tg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tg, err)
		}
		cfg, err := execConfigOf(c, tg)
		if err != nil {
			return nil, err
		}
		fixtures[cfg.fixture] = enginecorpus.FixtureFor(c.Fixture, tg.Release)
		byID := map[string]execRun{}
		for _, g := range cases {
			text, ok := judge.Answers.Text[g.ID][tg.String()]
			if !ok {
				// TestDDLCorpus fails a case the answers do not answer.
				continue
			}
			r := execRun{config: cfg, setup: strings.Join(g.Setup, "\x00"), statement: g.Statement}
			byID[g.ID] = r
			reads[r] = reads[r] || enginecorpus.ResultOf(text) == "ok"
			if !seen[r] {
				seen[r] = true
				runs = append(runs, r)
			}
		}
		runOf[tg.String()] = byID
	}

	// What each catalog holds before a case, which every case of it starts
	// from.
	before := map[execConfig]*enginecorpus.Snapshot{}
	for _, r := range runs {
		if reads[r] && before[r.config] == nil {
			before[r.config] = newCorpusCatalog(r.config, fixtures[r.config.fixture]).changeReadout()
		}
	}

	did := make([]enginecorpus.Did, len(runs))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				r := runs[i]
				var fixture *enginecorpus.Snapshot
				if reads[r] {
					fixture = before[r.config]
				}
				did[i] = judgeRun(judge, fixtures[r.config.fixture], r, fixture)
			}
		}()
	}
	for i := range runs {
		next <- i
	}
	close(next)
	wg.Wait()
	didIn := make(map[execRun]enginecorpus.Did, len(runs))
	for i, r := range runs {
		didIn[r] = did[i]
	}

	refused := map[execConfig]map[string]string{}
	var out []*enginecorpus.Judged
	for _, tg := range ddlcorpus.Targets {
		cfg, err := execConfigOf(c, tg)
		if err != nil {
			return nil, err
		}
		if refused[cfg] == nil {
			refused[cfg] = fixtureRefusals(cfg, fixtures[cfg.fixture])
		}
		j := judge.Target(tg)
		for stmt, v := range refused[cfg] {
			j.Refused(stmt, v)
		}
		for id, r := range runOf[tg.String()] {
			j.Case(id, didIn[r])
		}
		out = append(out, j)
	}
	return out, nil
}

// newCorpusCatalog is a catalog of cfg's version and
// lower_case_table_names holding the fixture.
func newCorpusCatalog(cfg execConfig, fixture []enginecorpus.FixtureFile) *Catalog {
	c := newCorpusSession(cfg)
	for _, f := range fixture {
		_, _ = c.Exec(f.Text, &ExecOptions{ContinueOnError: true})
	}
	return c
}

// newCorpusSession is an empty catalog of cfg's version and
// lower_case_table_names, in the session the recording ran its statements in:
// its client connects with collation utf8mb4_general_ci, which a string
// literal takes (the answers' COLLATION_CONNECTION), and as root from another
// host, root@%, the definer every answer records for an object made without
// one or with CURRENT_USER.
func newCorpusSession(cfg execConfig) *Catalog {
	c := New()
	c.SetVersion(cfg.version)
	c.SetLowerCaseTableNames(cfg.lowerCaseTableNames)
	c.SetCurrentUser("root", "%")
	if _, err := c.Exec("SET NAMES utf8mb4 COLLATE utf8mb4_general_ci", nil); err != nil {
		panic(err)
	}
	return c
}

// fixtureRefusals returns omni's verdict on each statement of the fixture it
// refuses, by file and line.
func fixtureRefusals(cfg execConfig, fixture []enginecorpus.FixtureFile) map[string]string {
	out := map[string]string{}
	c := newCorpusSession(cfg)
	for _, f := range fixture {
		res, err := c.Exec(f.Text, &ExecOptions{ContinueOnError: true})
		if err != nil {
			out[f.Name] = errorVerdict(err)
			continue
		}
		for _, x := range res {
			if x.Error != nil {
				out[fmt.Sprintf("%s:%d", f.Name, x.Line)] = errorVerdict(x.Error)
			}
		}
	}
	return out
}

// judgeRun runs a case's setup and statement on a catalog holding the
// fixture, as the recording ran them on a fixture built again for the case.
// before is what the catalog holds before the case, for a case whose
// changes are compared, else nil.
func judgeRun(judge *enginecorpus.Judge, fixture []enginecorpus.FixtureFile, r execRun, before *enginecorpus.Snapshot) enginecorpus.Did {
	var setup []string
	if r.setup != "" {
		setup = strings.Split(r.setup, "\x00")
	}
	return judge.Run(judgedCatalog{newCorpusCatalog(r.config, fixture)}, setup, r.statement, before)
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
	var refusal *Error
	var syntax *mysqlparser.ParseError
	switch {
	case errors.As(err, &refusal) && refusal.Code > 0:
		return strconv.Itoa(refusal.Code)
	case errors.As(err, &syntax):
		return parseCode(syntax)
	default:
		return "error"
	}
}
