package catalog

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/mysql/internal/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// ddlCorpus is the DDL corpus: what each statement of testdata/exec/cases
// does to a MySQL server's schema on each release and
// lower_case_table_names profile (testdata/exec/README.md).
var ddlCorpus = filepath.Join("testdata", "exec")

var mysqlSources = filepath.Join("..", "testdata", "sources.tsv")

const ddlCorpusBy = "mysql/catalog's TestDDLCorpus"

var updateDifferences = flag.Bool("update-differences", false, "write testdata/exec/differences.txt again from the committed answers")

// TestDDLCorpus holds the corpus's answers to its cases. With no server it
// writes every case again from the templates and each target's committed
// objects, and fails unless the answer files answer exactly those
// statements as the cases mean, each target's on the fixture its release
// builds now. A recording (OMNI_RECORD=1) records the targets
// OMNI_DDL_TARGETS names (every target when unset), each on servers of the
// release build for the answers and of the debug build for the sites, and
// writes the answers of the targets it recorded; OMNI_RECORD=verify records
// and writes nothing. OMNI_DDL_WORKERS sets how many servers of each build a
// target runs on (3), and OMNI_DDL_PARALLEL how many targets record at once
// (3).
//
// OMNI_DDL_TRY=<regexp>, in a recording, is a trial: only the cases whose
// ids match run, and nothing is written. OMNI_DDL_SWEEP=1 makes a trial a
// sweep: the answers alone, on targets of any release, by its image's tag
// when the corpus records no such release. OMNI_DDL_REPORT=<dir> writes
// what a recording saw that no answer keeps: each answer, each refusal's
// stack, each case's grammar reductions and how long it took.
func TestDDLCorpus(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	old, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	recordedOn := func(tg enginecorpus.Target) enginecorpus.RecordedOn {
		return enginecorpus.RecordedOn{Fixture: c.FixtureHash(tg.Release), Readout: ddlcorpus.ReadoutRevision}
	}
	if !enginetest.Recording(t) {
		answered := map[string]bool{}
		for _, byTarget := range old.Text {
			for tg := range byTarget {
				answered[tg] = true
			}
		}
		for _, tg := range ddlcorpus.Targets {
			on, ok := old.On[tg.String()]
			switch {
			case answered[tg.String()] && !ok:
				t.Errorf("index.tsv names nothing %s was recorded on: record it again (OMNI_DDL_TARGETS=%s)", tg, tg)
			case ok && on != recordedOn(tg):
				t.Errorf("%s was recorded on fixture %s and readout %d, not on fixture %s and readout %d: record it again (OMNI_DDL_TARGETS=%s)",
					tg, on.Fixture, on.Readout, recordedOn(tg).Fixture, ddlcorpus.ReadoutRevision, tg)
			}
		}
		for _, p := range enginecorpus.CheckCases(c, old) {
			t.Error(p)
		}
		checkDDLForms(t, answered)
		mtr, err := enginecorpus.LoadVendorTests(filepath.Join(ddlCorpus, "mtr.tsv"), ddlcorpus.MTRVerdicts)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range enginecorpus.CheckVendorTests("mtr.tsv", mtr, c, old) {
			t.Error(p)
		}
		checkDifferences(t, old, *updateDifferences)
		return
	}
	targets := ddlcorpus.Targets
	if v := os.Getenv("OMNI_DDL_TARGETS"); v != "" {
		targets = nil
		for _, f := range strings.Split(v, ",") {
			tg, err := enginecorpus.ParseTarget(strings.TrimSpace(f))
			if err != nil {
				t.Fatal(err)
			}
			targets = append(targets, tg)
		}
	}
	count := func(name string, def int) int {
		v := os.Getenv(name)
		if v == "" {
			return def
		}
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n < 1 {
			t.Fatalf("%s=%q: want a positive number", name, v)
		}
		return n
	}
	workers, parallel := count("OMNI_DDL_WORKERS", 3), count("OMNI_DDL_PARALLEL", 3)
	var only func(string) bool
	if v := os.Getenv("OMNI_DDL_TRY"); v != "" {
		re, err := regexp.Compile(v)
		if err != nil {
			t.Fatalf("OMNI_DDL_TRY=%q: %v", v, err)
		}
		only = re.MatchString
	}
	sweep := os.Getenv("OMNI_DDL_SWEEP") != ""
	if sweep && only == nil {
		t.Fatalf("OMNI_DDL_SWEEP is a trial: set OMNI_DDL_TRY")
	}
	recs := make([]*enginecorpus.Recording, len(targets))
	errs := make([]error, len(targets))
	var wg sync.WaitGroup
	slots := make(chan struct{}, parallel)
	start := time.Now()
	for i, tg := range targets {
		opts := ddlcorpus.Options{
			Options: enginecorpus.Options{
				Workers: workers,
				Only:    only,
				Sweep:   sweep,
				Log:     t.Logf,
			},
			LogDir: t.TempDir(),
		}
		var pin enginetest.Pin
		role, err := ddlcorpus.PinRole(tg.Release)
		switch {
		case err != nil && sweep:
			// A release the corpus does not record: its image by tag.
			pin = enginetest.Pin{Role: "sweep", Image: "mysql:" + tg.Release.String(), Tag: "mysql-" + tg.Release.String()}
		case err != nil:
			t.Fatal(err)
		default:
			if pin, err = enginetest.LoadPin(testcontainer.Pins, role); err != nil {
				t.Fatal(err)
			}
			debug, err := ddlcorpus.DebugPackage(tg.Release)
			if err != nil {
				t.Fatal(err)
			}
			if debug != "" && !sweep {
				opts.DebugPackage = enginetest.Fetched(t, mysqlSources, debug)
			}
			boundary, err := ddlcorpus.Boundary(tg.Release)
			if err != nil {
				t.Fatal(err)
			}
			opts.Trace = !boundary
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			recs[i], errs[i] = ddlcorpus.Record(context.Background(), c, pin, tg, opts)
		}()
	}
	wg.Wait()
	t.Logf("recorded %d targets in %s", len(targets), time.Since(start).Round(time.Second))
	var recorded []*enginecorpus.Recording
	for i := range targets {
		rec, err := recs[i], errs[i]
		if err != nil {
			t.Error(err)
			continue
		}
		problems := enginecorpus.CheckRecording(rec)
		for _, p := range problems {
			t.Error(p)
		}
		if dir := os.Getenv("OMNI_DDL_REPORT"); dir != "" {
			if err := writeDDLReport(dir, rec); err != nil {
				t.Error(err)
			}
		}
		// A recording that does not hold (two runs that disagree, a setup
		// that failed) writes nothing; one whose answers miss an intent
		// writes them, and the intent check fails on them until the case
		// or its intent is fixed.
		if len(rec.Problems) > 0 {
			t.Errorf("%s: not written, since the recording does not hold", rec.Target)
			continue
		}
		recorded = append(recorded, rec)
	}
	if sweep {
		return
	}
	if enginetest.Verifying(t) {
		// A verify run writes nothing and fails where a recording would
		// have written otherwise than the committed files hold.
		for _, rec := range recorded {
			name := rec.Target.String()
			if on, ok := old.On[name]; !ok || on != recordedOn(rec.Target) {
				t.Errorf("%s: index.tsv names another fixture or readout than the recording's: record it again (OMNI_DDL_TARGETS=%s)", name, name)
			}
			for _, p := range enginecorpus.VerifyRecording(ddlCorpus, old, rec, only) {
				t.Error(p)
			}
		}
		return
	}
	if only != nil {
		return
	}
	for _, rec := range recorded {
		name := rec.Target.String()
		var cases []enginecorpus.Recorded
		for _, g := range rec.Cases {
			cases = append(cases, enginecorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: rec.Answers[g.ID]})
		}
		if err := old.Merge(name, cases); err != nil {
			t.Fatal(err)
		}
		old.On[name] = recordedOn(rec.Target)
		header := fmt.Sprintf("# MySQL %s, %s (%s): every row the readout reads of the fixture, before any case.\n", rec.Target.Release, rec.Target.Profile, rec.Pin)
		if err := enginecorpus.WriteTargetFile(ddlCorpus, "baseline", name, header, rec.Baseline); err != nil {
			t.Fatal(err)
		}
		header = fmt.Sprintf("# MySQL %s, %s: the fixture's tables and columns, which the cases are written from.\n", rec.Target.Release, rec.Target.Profile)
		if err := enginecorpus.WriteTargetFile(ddlCorpus, "objects", name, header, rec.Objects.Text()); err != nil {
			t.Fatal(err)
		}
		if len(rec.Forms) > 0 {
			header = fmt.Sprintf("# MySQL %s, %s: each grammar form the debug build reduced reading a case, and the first case that reached it.\n", rec.Target.Release, rec.Target.Profile)
			if err := enginecorpus.WriteTargetFile(ddlCorpus, "forms", name, header, enginecorpus.FormsText(rec)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := old.Write(ddlCorpus); err != nil {
		t.Fatal(err)
	}
	checkDifferences(t, old, true)
}

// checkDifferences classifies the differences between neighboring releases
// (README.md, "Differences") and fails unless differences.txt holds them,
// or writes it.
func checkDifferences(t *testing.T, answers *enginecorpus.Answers, write bool) {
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
	if write {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != text {
		t.Errorf("%s does not hold the differences the answers show; run go test ./mysql/catalog -run '^TestDDLCorpus$' -update-differences and read the change", path)
	}
}

// checkDDLForms holds each release's recorded forms to its grammar and to
// grammar.tsv's scope (enginecorpus.CheckForms). Every answered target of a
// release with a grammar in sources.tsv has its forms file, and
// grammar.tsv's rows are held to the grammars once every such release has
// forms.
func checkDDLForms(t *testing.T, answered map[string]bool) {
	scope, err := enginecorpus.LoadScope(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	reached := map[string]map[string]bool{}
	var releases []enginecorpus.Version
	for _, tg := range ddlcorpus.Targets {
		source, err := ddlcorpus.GrammarSource(tg.Release)
		if err != nil {
			t.Fatal(err)
		}
		if source == "" {
			continue
		}
		release := tg.Release.String()
		if reached[release] == nil {
			reached[release] = map[string]bool{}
			releases = append(releases, tg.Release)
		}
		text := enginecorpus.ReadTargetFile(ddlCorpus, "forms", tg.String())
		if text == "" {
			if answered[tg.String()] {
				t.Errorf("%s: no forms/%s.txt; record it", tg, strings.ReplaceAll(tg.String(), "/", "-"))
			}
			continue
		}
		for f := range enginecorpus.ParseForms(text) {
			reached[release][f] = true
		}
	}
	var used []map[string]bool
	for _, release := range releases {
		if len(reached[release.String()]) == 0 {
			continue
		}
		source, _ := ddlcorpus.GrammarSource(release)
		src, err := os.ReadFile(enginetest.Fetched(t, mysqlSources, source))
		if err != nil {
			t.Fatal(err)
		}
		g, err := grammar.ReadBisonRules(string(src))
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		forms, u := scope.Forms(g)
		for _, p := range enginecorpus.CheckForms("MySQL "+release.String(), forms, reached[release.String()], enginecorpus.GrammarHas(g)) {
			t.Error(p)
		}
		used = append(used, u)
	}
	if len(used) == len(releases) {
		for _, p := range enginecorpus.UnusedScope(scope, used...) {
			t.Error(p)
		}
	}
}

// writeDDLReport writes what a recording saw that no answer keeps, and
// each answer and the baseline, for a trial to read.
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
		fmt.Fprintf(&b, "== %s  %s\n", id, rec.Took[id].Round(time.Millisecond))
		if s := rec.Stacks[id]; len(s) > 0 {
			fmt.Fprintf(&b, "stack: %s\n", strings.Join(s, " > "))
		}
		for _, f := range rec.Forms[id] {
			fmt.Fprintf(&b, "form: %s\n", f)
		}
		if a := rec.Answers[id]; a != nil {
			b.WriteString("| " + enginecorpus.IndentLines(strings.TrimSuffix(a.Text(), "\n"), "| "))
			b.WriteString("\n")
		}
	}
	name := strings.ReplaceAll(rec.Target.String(), "/", "-")
	if err := os.WriteFile(filepath.Join(dir, name+"-baseline.txt"), []byte(rec.Baseline), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".txt"), []byte(b.String()), 0o644)
}
