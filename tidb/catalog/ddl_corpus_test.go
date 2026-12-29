package catalog

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/tidb/internal/ddlcorpus"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

// ddlCorpus is the DDL corpus: what each statement of testdata/exec/cases
// does to a TiDB server's schema on each release it answers for
// (testdata/exec/README.md).
var ddlCorpus = filepath.Join("testdata", "exec")

var tidbSources = filepath.Join("..", "testdata", "sources.tsv")

const ddlCorpusBy = "tidb/catalog's TestDDLCorpus"

var updateDifferences = flag.Bool("update-differences", false, "write testdata/exec/differences.txt again from the committed answers")

// TestDDLCorpus holds the corpus's answers to its cases. With no server it
// writes every case again from the templates and each release's committed
// objects, and fails unless the answer files answer exactly those statements
// as the cases mean, each release's on the fixture it builds now. A recording
// (OMNI_RECORD=1) records the releases OMNI_DDL_TARGETS names, one at a time
// (every one when unset), each case twice on servers of its own, and writes
// the answers; OMNI_RECORD=verify records and writes nothing.
// OMNI_DDL_WORKERS sets how many servers each of the two runs has (2). Every
// recording runs under a guard of the machine's memory (README.md,
// "Recording").
//
// OMNI_DDL_FAMILIES=<family,...>, in a recording, records those families' cases
// alone and leaves the target's other answers as they are, so that a target
// can be recorded in parts. Answers of another fixture or readout go with the
// first part.
//
// OMNI_DDL_TRY=<regexp>, in a recording, is a trial: only the cases whose ids
// match run, and nothing is written. OMNI_DDL_SWEEP=1 makes a trial a sweep:
// the answers alone, once, on releases the corpus does not record too, by
// their image's tag. OMNI_DDL_REPORT=<dir> writes what a recording saw that no
// answer keeps: each answer with the line of its site, its forms and how long
// it took, and the servers' logs.
func TestDDLCorpus(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	old, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	old.Noun = "release"
	recordedOn := func(tg enginecorpus.Target) enginecorpus.RecordedOn {
		return enginecorpus.RecordedOn{Fixture: c.FixtureHash(tg.Release), Readout: ddlcorpus.ReadoutRevision}
	}
	if !enginetest.Recording(t) {
		for _, tg := range ddlcorpus.Targets {
			if on := old.On[tg.String()]; on != recordedOn(tg) {
				t.Errorf("%s was recorded on fixture %q and readout %d, not on fixture %s and readout %d: record it again (OMNI_DDL_TARGETS=%s)",
					tg, on.Fixture, on.Readout, recordedOn(tg).Fixture, ddlcorpus.ReadoutRevision, tg)
			}
		}
		for _, p := range enginecorpus.CheckCases(c, old) {
			t.Error(p)
		}
		checkDDLForms(t)
		itests, err := enginecorpus.LoadVendorTests(filepath.Join(ddlCorpus, "itests.tsv"), ddlcorpus.ITestVerdicts)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range enginecorpus.CheckVendorTests("itests.tsv", itests, c, old) {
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
	workers := 2
	if v := os.Getenv("OMNI_DDL_WORKERS"); v != "" {
		if _, err := fmt.Sscanf(v, "%d", &workers); err != nil || workers < 1 {
			t.Fatalf("OMNI_DDL_WORKERS=%q: want a positive number", v)
		}
	}
	var only func(string) bool
	if v := os.Getenv("OMNI_DDL_TRY"); v != "" {
		re, err := regexp.Compile(v)
		if err != nil {
			t.Fatalf("OMNI_DDL_TRY=%q: %v", v, err)
		}
		only = re.MatchString
	}
	part := false
	if v := os.Getenv("OMNI_DDL_FAMILIES"); v != "" {
		if only != nil {
			t.Fatal("OMNI_DDL_FAMILIES and OMNI_DDL_TRY: set one")
		}
		if only, err = ddlcorpus.InFamilies(c, strings.Split(v, ",")); err != nil {
			t.Fatal(err)
		}
		part = true
	}
	sweep := os.Getenv("OMNI_DDL_SWEEP") != ""
	if sweep && only == nil {
		t.Fatalf("OMNI_DDL_SWEEP is a trial: set OMNI_DDL_TRY")
	}
	for _, tg := range targets {
		rec, err := recordDDL(t, c, tg, ddlcorpus.Options{Part: part,
			Options: enginecorpus.Options{Workers: workers, Only: only, Sweep: sweep, Log: t.Logf}})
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
		// failed) writes nothing; one whose answers miss an intent writes them,
		// and the intent check fails on them until the case or its intent is
		// fixed.
		if len(rec.Problems) > 0 {
			t.Errorf("%s: not written, since the recording does not hold", tg)
			continue
		}
		if sweep {
			continue
		}
		name := tg.String()
		if enginetest.Verifying(t) {
			if old.On[name] != recordedOn(tg) {
				t.Errorf("%s: index.tsv names another fixture or readout than the recording's: record it again (OMNI_DDL_TARGETS=%s)", name, name)
			}
			for _, p := range enginecorpus.VerifyRecording(ddlCorpus, old, rec, only) {
				t.Error(p)
			}
			continue
		}
		if only != nil && !part {
			continue
		}
		if old.On[name] != recordedOn(tg) {
			// The answers of another fixture say nothing of this one.
			if err := old.Merge(name, nil); err != nil {
				t.Fatal(err)
			}
		}
		if err := writeDDLTarget(c, old, rec, only); err != nil {
			t.Fatal(err)
		}
		old.On[name] = recordedOn(tg)
		if err := old.Write(ddlCorpus); err != nil {
			t.Fatal(err)
		}
		if len(old.On) == len(ddlcorpus.Targets) {
			checkDifferences(t, old, true)
		}
	}
}

// checkDifferences classifies the differences between neighboring releases
// (README.md, "Differences") and fails unless differences.txt holds them, or
// writes it.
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
		t.Errorf("%s does not hold the differences the answers show; run go test ./tidb/catalog -run '^TestDDLCorpus$' -update-differences and read the change", path)
	}
}

// checkDDLForms holds each release's recorded forms to its parser.y and to
// grammar.tsv's scope (enginecorpus.CheckForms). grammar.tsv's rows are held
// to the grammars once every release has forms.
func checkDDLForms(t *testing.T) {
	scope, err := enginecorpus.LoadScope(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	var used []map[string]bool
	for _, tg := range ddlcorpus.Targets {
		text := enginecorpus.ReadTargetFile(ddlCorpus, "forms", tg.String())
		if text == "" {
			continue // the release has no answers, which fails above
		}
		source := ddlcorpus.Grammar(tg.Release)
		src, err := os.ReadFile(enginetest.Fetched(t, tidbSources, source))
		if err != nil {
			t.Fatal(err)
		}
		g, err := grammar.ReadBisonRules(string(src))
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		forms, u := scope.Forms(g)
		for _, p := range enginecorpus.CheckForms("TiDB "+tg.Release.String(), forms, enginecorpus.ParseForms(text), enginecorpus.GrammarHas(g)) {
			t.Error(p)
		}
		used = append(used, u)
	}
	if len(used) == len(ddlcorpus.Targets) {
		for _, p := range enginecorpus.UnusedScope(scope, used...) {
			t.Error(p)
		}
	}
}

// recordDDL records a target on servers of its pin.
func recordDDL(t *testing.T, c *enginecorpus.Corpus, tg enginecorpus.Target, opts ddlcorpus.Options) (*enginecorpus.Recording, error) {
	opts.LogDir = t.TempDir()
	if dir := os.Getenv("OMNI_DDL_REPORT"); dir != "" {
		var err error
		if opts.LogDir, err = filepath.Abs(filepath.Join(dir, "logs")); err != nil {
			return nil, err
		}
	}
	var pin enginetest.Pin
	role, err := ddlcorpus.PinRole(tg.Release)
	switch {
	case err != nil && opts.Sweep:
		// A release the corpus does not record: its image by tag.
		pin = enginetest.Pin{Role: "sweep", Image: "pingcap/tidb:v" + tg.Release.String(), Tag: "v" + tg.Release.String()}
	case err != nil:
		return nil, err
	default:
		if pin, err = enginetest.LoadPin(testcontainer.Pins, role); err != nil {
			return nil, err
		}
		if !opts.Sweep {
			source, err := ddlcorpus.Source(tg.Release)
			if err != nil {
				return nil, err
			}
			opts.Source = enginetest.Fetched(t, tidbSources, source)
		}
	}
	start := time.Now()
	rec, err := ddlcorpus.Record(context.Background(), c, pin, tg, opts)
	t.Logf("%s: recorded in %s", tg, time.Since(start).Round(time.Second))
	return rec, err
}

// writeDDLTarget writes a target's answers into the corpus's, those of the
// cases only accepts where it is a part, and the files that are its own.
func writeDDLTarget(c *enginecorpus.Corpus, answers *enginecorpus.Answers, rec *enginecorpus.Recording, only func(string) bool) error {
	name := rec.Target.String()
	var cases []enginecorpus.Recorded
	for _, g := range rec.Cases {
		cases = append(cases, enginecorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: rec.Answers[g.ID]})
	}
	if err := answers.MergeSome(name, cases, only); err != nil {
		return err
	}
	forms, err := ddlcorpus.FormsText(c, rec)
	if err != nil {
		return err
	}
	for _, f := range []struct{ kind, header, text string }{
		{"baseline", fmt.Sprintf("# TiDB %s (%s): every row the readout reads of the fixture, before any case.\n", rec.Target, rec.Pin), rec.Baseline},
		{"objects", fmt.Sprintf("# TiDB %s: the fixture's tables and columns, which the cases are written from.\n", rec.Target), rec.Objects.Text()},
		{"forms", fmt.Sprintf("# TiDB %s: each form of parser.y the release's parser reduced reading a case, and the first case that reached it.\n", rec.Target), forms},
	} {
		if err := enginecorpus.WriteTargetFile(ddlCorpus, f.kind, name, f.header, f.text); err != nil {
			return err
		}
	}
	return nil
}

// writeDDLReport writes what a recording saw that no answer keeps, and each
// answer, the baseline and the fixture's objects, for a trial to read.
func writeDDLReport(dir string, rec *enginecorpus.Recording) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	ids := make([]string, 0, len(rec.Cases))
	for _, g := range rec.Cases {
		ids = append(ids, g.ID)
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "== %s  %s\n", id, rec.Took[id].Round(time.Millisecond))
		a := rec.Answers[id]
		if a == nil {
			continue
		}
		if a.Line > 0 {
			fmt.Fprintf(&b, "at: %s (%s:%d)\n", a.Site, a.File, a.Line)
		}
		for _, f := range rec.Forms[id] {
			fmt.Fprintf(&b, "form: %s\n", f)
		}
		b.WriteString("| " + enginecorpus.IndentLines(strings.TrimSuffix(a.Text(), "\n"), "| ") + "\n")
	}
	name := rec.Target.String()
	for kind, text := range map[string]string{"baseline": rec.Baseline, "objects": rec.Objects.Text()} {
		if err := os.WriteFile(filepath.Join(dir, name+"-"+kind+".txt"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, name+".txt"), []byte(b.String()), 0o644)
}
