package catalog

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/enginetest/mysqlsource"
	"github.com/bytebase/omni/mariadb/internal/ddlcorpus"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
)

// ddlCorpus is the DDL corpus: what each statement of testdata/exec/cases
// does to a MariaDB server's schema on each release it answers for
// (testdata/exec/README.md).
var ddlCorpus = filepath.Join("testdata", "exec")

var mariadbSources = filepath.Join("..", "testdata", "sources.tsv")

const ddlCorpusBy = "mariadb/catalog's TestDDLCorpus"

var updateDifferences = flag.Bool("update-differences", false, "write testdata/exec/differences.txt again from the committed answers")

// TestDDLCorpus holds the corpus's answers to its cases. With no server it
// writes every case again from the templates and each target's committed
// objects, and fails unless the answer files answer exactly those statements
// as the cases mean, each target's on the fixture its release builds now. A
// recording (OMNI_RECORD=1) records the targets OMNI_DDL_TARGETS names, one
// at a time (every one when unset), each case twice on servers of its own and
// once more on servers gdb is attached to, and writes the answers;
// OMNI_RECORD=verify records and writes nothing. OMNI_DDL_FAMILIES names the
// families to record, separated by commas, and leaves the answers of the
// others as they are; OMNI_DDL_WORKERS sets how many servers each of the
// three runs has (2). Every recording runs under a guard of the machine's
// memory (README.md, "Recording").
//
// OMNI_DDL_TRY=<regexp>, in a recording, is a trial: only the cases whose ids
// match run, and nothing is written. OMNI_DDL_REPORT=<dir> writes what a
// recording saw that no answer keeps: each answer, each refusal's stack and
// line, each case's grammar forms and how long it took.
func TestDDLCorpus(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	old, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	if !enginetest.Recording(t) {
		for _, tg := range ddlcorpus.Targets {
			if on, now := old.On[tg.String()], recordedOn(c, tg); on != now {
				t.Errorf("%s was recorded on fixture %q and readout %d, not on fixture %s and readout %d: record it again (OMNI_DDL_TARGETS=%s)",
					tg, on.Fixture, on.Readout, now.Fixture, now.Readout, tg)
			}
		}
		for _, p := range enginecorpus.CheckCases(c, old) {
			t.Error(p)
		}
		checkForms(t)
		checkDifferences(t, old)
		return
	}
	targets := ddlcorpus.Targets
	if v := os.Getenv("OMNI_DDL_TARGETS"); v != "" {
		targets = nil
		for f := range strings.SplitSeq(v, ",") {
			tg, err := enginecorpus.ParseTarget(strings.TrimSpace(f))
			if err != nil {
				t.Fatal(err)
			}
			targets = append(targets, tg)
		}
	}
	workers := 2
	if v := os.Getenv("OMNI_DDL_WORKERS"); v != "" {
		if workers, err = strconv.Atoi(v); err != nil || workers < 1 {
			t.Fatalf("OMNI_DDL_WORKERS=%q: want a positive number", v)
		}
	}
	asked := partOf(t, c, os.Getenv("OMNI_DDL_FAMILIES"))
	only, trial := asked, false
	if v := os.Getenv("OMNI_DDL_TRY"); v != "" {
		re, err := regexp.Compile(v)
		if err != nil {
			t.Fatalf("OMNI_DDL_TRY=%q: %v", v, err)
		}
		only, trial = func(id string) bool { return asked(id) && re.MatchString(id) }, true
	}
	for _, tg := range targets {
		rec, err := recordDDL(t, tg, c, enginecorpus.Options{Workers: workers, Only: only, Log: t.Logf, Trace: true})
		if err != nil {
			t.Error(err)
			continue
		}
		for _, p := range enginecorpus.CheckRecording(rec) {
			t.Error(p)
		}
		if dir := os.Getenv("OMNI_DDL_REPORT"); dir != "" {
			if err := writeDDLReport(dir, rec); err != nil {
				t.Error(err)
			}
		}
		// A recording that does not hold (two runs that disagree, a setup that
		// failed, a server killed) writes nothing; one whose answers miss an
		// intent writes them, and the intent check fails on them until the case
		// or its intent is fixed.
		name := tg.String()
		switch {
		case len(rec.Problems) > 0:
			t.Errorf("%s: not written, since the recording does not hold", name)
		case enginetest.Verifying(t):
			if old.On[name] != recordedOn(c, tg) {
				t.Errorf("%s: index.tsv names another fixture or readout than the recording's: record it again (OMNI_DDL_TARGETS=%s)", name, name)
			}
			for _, p := range enginecorpus.VerifyRecording(ddlCorpus, old, rec, only) {
				t.Error(p)
			}
			if trial {
				continue
			}
			for _, f := range targetFiles(old, rec, asked) {
				if want := enginecorpus.ReadTargetFile(ddlCorpus, f.kind, name); want != f.text {
					t.Errorf("%s: its %s file differs from the recording:\n%s", name, f.kind, enginecorpus.LineDiff(want, f.text))
				}
			}
		case !trial:
			if err := writeDDLTarget(c, old, rec, asked); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func recordedOn(c *enginecorpus.Corpus, tg enginecorpus.Target) enginecorpus.RecordedOn {
	return enginecorpus.RecordedOn{Fixture: c.FixtureHash(tg.Release), Readout: ddlcorpus.ReadoutRevision}
}

// partOf is the cases of the families named, of every family for "". A
// mutation's id starts with that of the case it is of.
func partOf(t *testing.T, c *enginecorpus.Corpus, families string) func(id string) bool {
	if families == "" {
		return func(string) bool { return true }
	}
	ids := map[string]bool{}
	for name := range strings.SplitSeq(families, ",") {
		i := slices.IndexFunc(c.Families, func(f *enginecorpus.Family) bool { return f.Name == strings.TrimSpace(name) })
		if i < 0 {
			t.Fatalf("OMNI_DDL_FAMILIES: no cases/%s.tsv", strings.TrimSpace(name))
		}
		for _, cs := range c.Families[i].Cases {
			ids[cs.ID] = true
		}
	}
	return func(id string) bool {
		written, _, _ := strings.Cut(id, "/")
		return ids[written]
	}
}

// recordDDL records a target on servers of its pin.
func recordDDL(t *testing.T, tg enginecorpus.Target, c *enginecorpus.Corpus, o enginecorpus.Options) (*enginecorpus.Recording, error) {
	role, err := ddlcorpus.PinRole(tg.Release)
	if err != nil {
		return nil, err
	}
	pin, err := enginetest.LoadPin(testcontainer.Pins, role)
	if err != nil {
		return nil, err
	}
	symbols, yacc, err := ddlcorpus.Sources(tg.Release)
	if err != nil {
		return nil, err
	}
	opts := ddlcorpus.Options{Options: o, LogDir: t.TempDir(),
		Symbols: enginetest.Fetched(t, mariadbSources, symbols), Grammar: enginetest.Fetched(t, mariadbSources, yacc)}
	start := time.Now()
	rec, err := ddlcorpus.Record(context.Background(), c, pin, tg, opts)
	if err == nil {
		t.Logf("%s: %d cases recorded in %s", tg, len(rec.Cases), time.Since(start).Round(time.Second))
	}
	return rec, err
}

// writeDDLTarget writes the answers of the cases asked for into the corpus's,
// and the files that are the target's own. Answers recorded on another
// fixture or readout go, those of the other families among them: they record
// again.
func writeDDLTarget(c *enginecorpus.Corpus, answers *enginecorpus.Answers, rec *enginecorpus.Recording, asked func(id string) bool) error {
	name, on := rec.Target.String(), recordedOn(c, rec.Target)
	if answers.On[name] != on {
		if err := answers.Merge(name, nil); err != nil {
			return err
		}
		answers.On[name] = on
	}
	files := targetFiles(answers, rec, asked)
	var cases []enginecorpus.Recorded
	for _, g := range rec.Cases {
		cases = append(cases, enginecorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: rec.Answers[g.ID]})
	}
	if err := answers.MergeSome(name, cases, asked); err != nil {
		return err
	}
	for _, f := range files {
		if err := enginecorpus.WriteTargetFile(ddlCorpus, f.kind, name, f.header, f.text); err != nil {
			return err
		}
	}
	return answers.Write(ddlCorpus)
}

type targetFile struct{ kind, header, text string }

// targetFiles are the files of a target's own after a recording of the cases
// asked for. answers are those before it, whose other cases keep their forms.
func targetFiles(answers *enginecorpus.Answers, rec *enginecorpus.Recording, asked func(id string) bool) []targetFile {
	tg := rec.Target
	kept := func(id string) bool {
		_, answered := answers.Answer(id, tg.String())
		return answered && !asked(id)
	}
	return []targetFile{
		{"baseline", fmt.Sprintf("# MariaDB %s, %s (%s): every row the readout reads of the fixture, before any case.\n", tg.Release, tg.Profile, rec.Pin), rec.Baseline},
		{"objects", fmt.Sprintf("# MariaDB %s, %s: the fixture's tables and columns, which the cases are written from.\n", tg.Release, tg.Profile), rec.Objects.Text()},
		{"forms", fmt.Sprintf("# MariaDB %s, %s: each form of sql_yacc.yy the server reduced reading a case, and the first case of each family that reached it.\n", tg.Release, tg.Profile),
			ddlcorpus.FormsText(enginecorpus.ReadTargetFile(ddlCorpus, "forms", tg.String()), rec, kept)},
	}
}

// checkForms holds each release's recorded forms to its grammar and to
// grammar.tsv's scope (enginecorpus.CheckForms), and grammar.tsv's rows to the
// grammars. A form is one of the default grammar or of sql_mode=ORACLE's.
func checkForms(t *testing.T) {
	scope, err := enginecorpus.LoadScope(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	reached := map[string]map[string]bool{}
	for _, tg := range ddlcorpus.Targets {
		release := tg.Release.String()
		if reached[release] == nil {
			reached[release] = map[string]bool{}
		}
		for f := range enginecorpus.ParseForms(enginecorpus.ReadTargetFile(ddlCorpus, "forms", tg.String())) {
			reached[release][f] = true
		}
	}
	var used []map[string]bool
	for _, release := range ddlcorpus.SiteReleases() {
		_, yacc, err := ddlcorpus.Sources(release)
		if err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile(enginetest.Fetched(t, mariadbSources, yacc))
		if err != nil {
			t.Fatal(err)
		}
		gs := map[string]*grammar.Grammar{}
		for _, of := range []string{"MARIADB", "ORACLE"} {
			text, err := grammar.Conditional(string(src), of)
			if err == nil {
				gs[of], err = grammar.ReadBisonRules(text)
			}
			if err != nil {
				t.Fatalf("%s: %v", yacc, err)
			}
		}
		forms, u := scope.Forms(gs["MARIADB"])
		used = append(used, u)
		has, hasOracle := enginecorpus.GrammarHas(gs["MARIADB"]), enginecorpus.GrammarHas(gs["ORACLE"])
		for _, p := range enginecorpus.CheckForms("MariaDB "+release.String(), forms, reached[release.String()], func(f string) bool { return has(f) || hasOracle(f) }) {
			t.Error(p)
		}
	}
	for _, p := range enginecorpus.UnusedScope(scope, used...) {
		t.Error(p)
	}
}

// checkDifferences classifies the differences between neighboring releases
// (README.md, "Differences") and fails unless differences.txt holds them, or
// writes it.
func checkDifferences(t *testing.T, answers *enginecorpus.Answers) {
	eq, err := enginecorpus.ReadEquivalences(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := ddlcorpus.Classify(ddlCorpus, answers, eq)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range eq.Stale(ds) {
		t.Error(p)
	}
	text := ddlcorpus.DifferencesText(ds)
	path := filepath.Join(ddlCorpus, "differences.txt")
	if *updateDifferences {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != text {
		t.Errorf("%s does not hold the differences the answers show; run go test ./mariadb/catalog -run '^TestDDLCorpus$' -update-differences and read the change", path)
	}
}

// writeDDLReport writes what a recording saw that no answer keeps, and each
// answer and the baseline, for a trial to read.
func writeDDLReport(dir string, rec *enginecorpus.Recording) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	ids := make([]string, 0, len(rec.Cases))
	for _, g := range rec.Cases {
		ids = append(ids, g.ID)
	}
	sort.Strings(ids)
	for _, id := range ids {
		a := rec.Answers[id]
		if a == nil {
			continue // a run that failed did not reach it
		}
		fmt.Fprintf(&b, "== %s  %s\n", id, rec.Took[id].Round(time.Millisecond))
		if s := rec.Stacks[id]; len(s) > 0 {
			fmt.Fprintf(&b, "stack: %s, line %d\n", strings.Join(s, " > "), a.Line)
		}
		for _, f := range rec.Forms[id] {
			fmt.Fprintf(&b, "form: %s\n", f)
		}
		b.WriteString("| " + enginecorpus.IndentLines(strings.TrimSuffix(a.Text(), "\n"), "| ") + "\n")
	}
	name := strings.ReplaceAll(rec.Target.String(), "/", "-")
	if err := os.WriteFile(filepath.Join(dir, name+"-baseline.txt"), []byte(rec.Baseline), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".txt"), []byte(b.String()), 0o644)
}

// TestDDLSites holds the corpus's answers to the places in each release's
// source that raise an error (testdata/exec/sites, README.md's "Error
// sites"), as enginecorpus.Sites says. A recording reads each release's
// source from the tarball sources.tsv names.
func TestDDLSites(t *testing.T) {
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	sites := &enginecorpus.Sites{
		Dir: ddlCorpus, Releases: ddlcorpus.SiteReleases(), Engine: "MariaDB",
		Read: func(t testing.TB, release enginecorpus.Version) ([]enginecorpus.SiteRow, error) {
			return ddlcorpus.ReadSites(mysqlsource.Tree(t, mariadbSources, ddlcorpus.SourceTarball(release)))
		},
		Frame: ddlcorpus.SiteFrame, Waivers: ddlcorpus.WaiverClasses,
	}
	sites.Check(t, answers)
}
