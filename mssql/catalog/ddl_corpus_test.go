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
	"github.com/bytebase/omni/mssql/internal/ddlcorpus"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
)

// ddlCorpus is the DDL corpus: what each statement of testdata/exec/cases does
// to a SQL Server database's schema on each release and collation. A trial may
// keep its answers in a copy of it, which OMNI_DDL_CORPUS names.
var ddlCorpus = func() string {
	if d := os.Getenv("OMNI_DDL_CORPUS"); d != "" {
		return d
	}
	return filepath.Join("testdata", "exec")
}()

const ddlCorpusBy = "mssql/catalog's TestDDLCorpus"

var updateDifferences = flag.Bool("update-differences", false, "write testdata/exec/differences.txt again from the committed answers")

// TestDDLCorpus holds the corpus's answers to its cases. With no server it
// writes every case again from the templates and each target's committed
// objects, and fails unless the answer files answer exactly those statements
// as the cases mean. A recording (OMNI_RECORD=1) records the targets
// OMNI_DDL_TARGETS names, each on two containers, one a run; OMNI_RECORD=verify
// records and writes nothing. OMNI_DDL_WORKERS sets how many databases, each
// running one case at a time, a container holds (3).
//
// OMNI_DDL_CASES=<regexp> records a part: only the cases whose ids match, whose
// answers alone it replaces. A part recorded on another fixture, readout or
// image than the target's answers starts the target again, and the parts that
// follow give it the other cases' answers.
//
// OMNI_DDL_TRY=<regexp>, in a recording, is a trial: only the cases whose ids
// match run, and nothing is written. OMNI_DDL_SWEEP=1 makes a trial a sweep:
// one run, the answers alone. OMNI_DDL_AUTOCOMMIT=1 makes a trial run every
// case outside a transaction. OMNI_DDL_CHECK sets after how many cases a reset
// is read back (1). OMNI_DDL_BASE=1 makes a sweep report the rows of the
// server's base tables each case changed, with one worker. OMNI_DDL_REPORT=<dir>
// writes what a recording saw that no answer keeps: how long each case took,
// beside its answer.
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
		for _, tg := range ddlcorpus.Targets {
			if on := old.On[tg.String()]; on != recordedOn(tg) {
				t.Errorf("%s was recorded on fixture %q and readout %d, not on fixture %s and readout %d: record it again (OMNI_DDL_TARGETS=%s)",
					tg, on.Fixture, on.Readout, recordedOn(tg).Fixture, ddlcorpus.ReadoutRevision, tg)
			}
		}
		for _, p := range enginecorpus.CheckCases(c.Corpus, old) {
			t.Error(p)
		}
		checkDifferences(t, old, *updateDifferences)
		return
	}
	ctx := context.Background()
	var targets []enginecorpus.Target
	for _, f := range strings.Split(os.Getenv("OMNI_DDL_TARGETS"), ",") {
		tg, err := enginecorpus.ParseTarget(strings.TrimSpace(f))
		if err != nil {
			t.Fatalf("OMNI_DDL_TARGETS: %v", err)
		}
		targets = append(targets, tg)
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
	matching := func(name string) func(string) bool {
		v := os.Getenv(name)
		if v == "" {
			return nil
		}
		re, err := regexp.Compile(v)
		if err != nil {
			t.Fatalf("%s=%q: %v", name, v, err)
		}
		return re.MatchString
	}
	trial, part := matching("OMNI_DDL_TRY"), matching("OMNI_DDL_CASES")
	if trial != nil && part != nil {
		t.Fatal("OMNI_DDL_TRY is a trial and OMNI_DDL_CASES a recording: set one")
	}
	only := trial
	if part != nil {
		only = part
	}
	opts := ddlcorpus.Options{
		Options: enginecorpus.Options{
			Workers: count("OMNI_DDL_WORKERS", 3),
			Only:    only,
			Sweep:   os.Getenv("OMNI_DDL_SWEEP") != "",
			Log:     t.Logf,
		},
		MemoryMB:   4096,
		CheckEvery: count("OMNI_DDL_CHECK", 1),
		Autocommit: os.Getenv("OMNI_DDL_AUTOCOMMIT") != "",
	}
	base := map[string][]string{}
	if os.Getenv("OMNI_DDL_BASE") != "" {
		if !opts.Sweep || opts.Workers != 1 || os.Getenv("OMNI_DDL_REPORT") == "" {
			t.Fatal("OMNI_DDL_BASE goes with OMNI_DDL_SWEEP=1, OMNI_DDL_WORKERS=1 and OMNI_DDL_REPORT")
		}
		opts.Base = func(id string, changed []string) { base[id] = changed }
	}
	if (opts.Sweep || opts.Autocommit) && trial == nil {
		t.Fatal("OMNI_DDL_SWEEP and OMNI_DDL_AUTOCOMMIT are trials: set OMNI_DDL_TRY")
	}
	start := time.Now()
	var recorded []*enginecorpus.Recording
	for _, tg := range targets {
		role, err := ddlcorpus.PinRole(tg.Release)
		if err != nil {
			t.Fatal(err)
		}
		pin, err := enginetest.LoadPin(testcontainer.Pins, role)
		if err != nil {
			t.Fatal(err)
		}
		rec, err := ddlcorpus.Record(ctx, c.Corpus, pin, tg, opts)
		if err != nil {
			t.Error(err)
			continue
		}
		if len(rec.Cases) == 0 {
			t.Errorf("%s: no case's id matches", rec.Target)
			continue
		}
		for _, p := range enginecorpus.CheckRecording(rec) {
			t.Error(p)
		}
		if dir := os.Getenv("OMNI_DDL_REPORT"); dir != "" {
			if err := writeDDLReport(dir, rec, base); err != nil {
				t.Error(err)
			}
		}
		if len(rec.Problems) > 0 {
			t.Errorf("%s: not written, since the recording does not hold", rec.Target)
			continue
		}
		recorded = append(recorded, rec)
	}
	t.Logf("recorded %d targets in %s", len(targets), time.Since(start).Round(time.Second))
	if enginetest.Verifying(t) {
		for _, rec := range recorded {
			for _, p := range enginecorpus.VerifyRecording(ddlCorpus, old, rec, only) {
				t.Error(p)
			}
		}
		return
	}
	if trial != nil {
		return
	}
	for _, rec := range recorded {
		if err := writeDDLTarget(old, rec, recordedOn(rec.Target), part); err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Write(ddlCorpus); err != nil {
		t.Fatal(err)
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
		t.Errorf("%s does not hold the differences the answers show; run go test ./mssql/catalog -run '^TestDDLCorpus$' -update-differences and read the change", path)
	}
}

// writeDDLTarget writes a target's answers into the corpus's, those of the
// cases part names or, where it is nil, all, and the files that are its own.
func writeDDLTarget(answers *enginecorpus.Answers, rec *enginecorpus.Recording, on enginecorpus.RecordedOn, part func(string) bool) error {
	name := rec.Target.String()
	header := fmt.Sprintf("# SQL Server %s, %s (%s): ", rec.Target.Release, rec.Target.Profile, rec.Pin)
	baseline := header + "every row the readout reads of the fixture, before any case.\n"
	if part != nil {
		// The answers a part leaves as they were are this server's only where
		// it built the same fixture and read it the same way.
		was, err := os.ReadFile(enginecorpus.TargetFile(ddlCorpus, "baseline", name))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if answers.On[name] != on || string(was) != baseline+rec.Baseline {
			part = nil
		}
	}
	var cases []enginecorpus.Recorded
	for _, g := range rec.Cases {
		cases = append(cases, enginecorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: rec.Answers[g.ID]})
	}
	if err := answers.MergeSome(name, cases, part); err != nil {
		return err
	}
	answers.On[name] = on
	for _, f := range []struct{ kind, header, text string }{
		{"baseline", baseline, rec.Baseline},
		{"objects", header + "the fixture's objects and their parts, which the cases are written from.\n", rec.Objects.Text()},
	} {
		if err := enginecorpus.WriteTargetFile(ddlCorpus, f.kind, name, f.header, f.text); err != nil {
			return err
		}
	}
	return nil
}

// writeDDLReport writes what a recording saw that no answer keeps, and each
// answer and the baseline, for a trial to read.
func writeDDLReport(dir string, rec *enginecorpus.Recording, base map[string][]string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	ids := make([]string, 0, len(rec.Cases))
	byID := map[string]enginecorpus.Generated{}
	for _, g := range rec.Cases {
		ids = append(ids, g.ID)
		byID[g.ID] = g
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "== %s  %s\n", id, rec.Took[id].Round(time.Millisecond))
		fmt.Fprintf(&b, "op: %s\nintent: %s\n", byID[id].Op, byID[id].Intent)
		if a := rec.Answers[id]; a != nil {
			b.WriteString("| " + enginecorpus.IndentLines(strings.TrimSuffix(a.Text(), "\n"), "| ") + "\n")
		}
		for _, l := range base[id] {
			b.WriteString("base: " + l + "\n")
		}
	}
	name := strings.ReplaceAll(rec.Target.String(), "/", "-")
	if err := os.WriteFile(filepath.Join(dir, name+"-baseline.txt"), []byte(rec.Baseline), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, name+"-objects.txt"), []byte(rec.Objects.Text()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".txt"), []byte(b.String()), 0o644)
}
