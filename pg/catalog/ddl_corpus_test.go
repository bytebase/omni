package catalog

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/pg/internal/ddlcorpus"
	"github.com/bytebase/omni/pg/internal/pgsource"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// ddlCorpus is the DDL corpus: what each statement of testdata/exec/cases
// does to PostgreSQL's system catalogs on every release Bytebase supports
// (docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md).
var ddlCorpus = filepath.Join("testdata", "exec")

// ddlOperations holds each release's operation table, which the cases name
// their operations from (pg/internal/pgsource).
var ddlOperations = filepath.Join("..", "testdata", "ddl")

// updateDifferences writes the difference file again from the committed
// answers, after a change to the equivalence tables or the classification.
var updateDifferences = flag.Bool("update-differences", false, "write testdata/exec/differences.txt again from the committed answers")

// TestDDLCorpus holds the corpus's answers to its cases. With no server it
// generates every case again from the templates and each release's
// committed objects, and fails unless the answer files answer exactly those
// statements. A recording (OMNI_RECORD=1) records the releases
// OMNI_DDL_RELEASES names (18 when unset; "all" for every release, which a
// fixture change needs), each twice on fresh servers and every release at
// once, and writes the answers of every release whose recording held and
// whose fixture check passes;
// OMNI_RECORD=verify records and compares without writing. OMNI_DDL_WORKERS sets how many cases run at once
// on each server (4).
//
// OMNI_DDL_CASES=<regexp> records only the cases whose ids match, on the
// releases OMNI_DDL_RELEASES names, and replaces only their answers. It is
// refused when the fixture, the readout or a release's pin changed since the
// answers were recorded, which changes every case's answer, and a release
// whose baseline or objects come out otherwise than committed writes
// nothing.
//
// OMNI_DDL_TRY=<regexp>, with no recording, is a trial (design §6.3): the
// cases whose ids match run once on warm servers of the releases
// OMNI_DDL_TRY_RELEASES names (12 and 18 when unset), and the test reports
// each one's result, site and checks, and writes nothing. The servers are
// containers named omni-ddl-try-<slot>-pg<release>, which stay up for the
// next trial; OMNI_DDL_TRY_SLOT (main) gives each person or agent its own.
func TestDDLCorpus(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ddlcorpus.CheckOperations(c, ddlOperations) {
		t.Error(p)
	}
	exempt, err := ddlcorpus.ReadFormExemptions(c, ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	if pattern := os.Getenv("OMNI_DDL_TRY"); pattern != "" && !enginetest.Recording(t) {
		tryDDLCases(t, c, pattern, exempt)
		return
	}
	if !enginetest.Recording(t) {
		for _, p := range ddlcorpus.CheckCases(c, ddlCorpus) {
			t.Error(p)
		}
		checkCoverage(t, c)
		checkDifferences(t, *updateDifferences)
		return
	}
	releases := ddlReleases(t)
	workers := 4
	if v := os.Getenv("OMNI_DDL_WORKERS"); v != "" {
		if workers, err = strconv.Atoi(v); err != nil || workers < 1 {
			t.Fatalf("OMNI_DDL_WORKERS=%q: want a positive number", v)
		}
	}
	old, err := ddlcorpus.ReadAnswers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	// A new fixture, or a new readout, changes every release's answers.
	newFixture := old.Fixture != c.FixtureHash() || old.Fixture != "" && old.Readout != ddlcorpus.ReadoutRevision
	if old.Fixture != "" && newFixture && len(releases) != len(ddlcorpus.Releases) {
		t.Fatalf("the fixture or the readout changed, so every release records again: OMNI_DDL_RELEASES=all")
	}
	// A recording of some cases keeps every other case's answer, which holds
	// only while what every answer depends on beyond its case's row holds.
	var match *regexp.Regexp
	if pattern := os.Getenv("OMNI_DDL_CASES"); pattern != "" {
		if match, err = regexp.Compile(pattern); err != nil {
			t.Fatalf("OMNI_DDL_CASES=%q: %v", pattern, err)
		}
		if old.Fixture == "" || newFixture {
			t.Fatalf("OMNI_DDL_CASES records some cases, but the fixture or the readout changed since the answers were recorded: record every case, OMNI_DDL_RELEASES=all")
		}
		// A pattern that names no case row and no answer is a mistake; one
		// that names only answers drops them.
		if !slices.ContainsFunc(c.Families, func(f *enginecorpus.Family) bool {
			return slices.ContainsFunc(f.Cases, func(cs enginecorpus.Case) bool { return match.MatchString(cs.ID) })
		}) && !slices.ContainsFunc(slices.Collect(maps.Keys(old.Text)), match.MatchString) {
			t.Fatalf("OMNI_DDL_CASES=%q matches no case and no answer", pattern)
		}
	}
	verify := enginetest.Verifying(t)
	merged, err := ddlcorpus.ReadAnswers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	// Every release records at once, each on its own two servers, and reads
	// its own source: the sites its errors name, and the forms its grammar
	// writes.
	recs := make([]*ddlcorpus.Recording, len(releases))
	errs := make([]error, len(releases))
	forms := make([]map[string][]string, len(releases))
	var wg sync.WaitGroup
	for i, r := range releases {
		pin, err := enginetest.LoadPin(testcontainer.Pins, ddlcorpus.PinRole(r))
		if err != nil {
			t.Fatal(err)
		}
		if match != nil && !ddlcorpus.RecordedOn(ddlCorpus, r, pin) {
			t.Fatalf("OMNI_DDL_CASES records some cases, but PostgreSQL %d's answers were recorded on another pin than %s: record every case, OMNI_DDL_RELEASES=all", r, pin)
		}
		root := pgsource.Tree(t, pin.Tag)
		opts := ddlcorpus.Options{Workers: workers, Log: t.Logf, Match: match}
		wg.Add(1)
		go func() {
			defer wg.Done()
			name, f, err := readSource(root)
			if err != nil {
				errs[i] = err
				return
			}
			forms[i] = f
			opts.Name = name
			recs[i], errs[i] = ddlcorpus.Record(context.Background(), c, pin, r, opts)
		}()
	}
	wg.Wait()
	var recorded []*ddlcorpus.Recording
	for i := range releases {
		rec, err := recs[i], errs[i]
		if err != nil {
			t.Error(err)
			continue
		}
		// An answer that misses its intent is still the release's answer:
		// it is written, and fails here and on every replay until the case
		// is fixed. A fixture problem keeps the release's old answers.
		for _, p := range ddlcorpus.CheckRecording(rec) {
			t.Error(p)
		}
		problems := ddlcorpus.CheckFixture(c, ddlCorpus, old, rec)
		if match != nil {
			problems = append(problems, ddlcorpus.CheckSelection(old, rec)...)
			if !verify {
				problems = append(problems, ddlcorpus.CheckReleaseFiles(ddlCorpus, rec)...)
			}
		}
		for _, p := range problems {
			t.Error(p)
		}
		if verify {
			for _, p := range ddlcorpus.VerifyRecording(ddlCorpus, old, rec) {
				t.Error(p)
			}
			continue
		}
		if len(problems) == 0 {
			recorded = append(recorded, rec)
		}
	}
	// The form check fails from the end of batch 1 (design §7). It asks
	// only of the operations the corpus has cases of, against the newest
	// release's grammar, and reads the trees a recording prints, which no
	// answer file keeps, so it runs when the newest release records every
	// case and not on a replay.
	if i := slices.Index(releases, ddlcorpus.Releases[len(ddlcorpus.Releases)-1]); i >= 0 && match == nil {
		for _, p := range ddlcorpus.CheckForms(recs, forms[i], exempt) {
			t.Error("form check: " + p)
		}
	}
	if verify || newFixture && len(recorded) != len(ddlcorpus.Releases) {
		// a new fixture's answers are written for every release or none
		return
	}
	// A release whose recording holds a problem keeps the answers it had;
	// the others are written, so that a fix records only what failed
	// (OMNI_DDL_RELEASES).
	for _, rec := range recorded {
		if err := merged.Merge(rec); err != nil {
			t.Fatal(err)
		}
		if err := ddlcorpus.WriteRelease(ddlCorpus, rec); err != nil {
			t.Fatal(err)
		}
	}
	merged.Fixture, merged.Readout = c.FixtureHash(), ddlcorpus.ReadoutRevision
	if err := merged.Write(ddlCorpus); err != nil {
		t.Fatal(err)
	}
	if !t.Failed() {
		checkDifferences(t, true)
	}
}

// tryDDLCases runs a trial: the cases matching pattern, once, on warm
// servers, reported and never written.
func tryDDLCases(t *testing.T, c *ddlcorpus.Corpus, pattern string, exempt []ddlcorpus.FormExemption) {
	match, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("OMNI_DDL_TRY=%q: %v", pattern, err)
	}
	releases := []int{12, 18}
	if v := os.Getenv("OMNI_DDL_TRY_RELEASES"); v != "" {
		releases = nil
		for _, f := range strings.Split(v, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil {
				t.Fatalf("OMNI_DDL_TRY_RELEASES=%q: want release numbers separated by commas", v)
			}
			releases = append(releases, n)
		}
	}
	slot := os.Getenv("OMNI_DDL_TRY_SLOT")
	if slot == "" {
		slot = "main"
	}
	tables, guards, err := ddlcorpus.ReadTables(ddlOperations)
	if err != nil {
		t.Fatal(err)
	}
	waivers, err := ddlcorpus.ReadWaivers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	outside, err := ddlcorpus.ReadOutside(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	recs := make([]*ddlcorpus.Recording, len(releases))
	grammars := make([]map[string][]string, len(releases))
	fixture := make([][]string, len(releases))
	old, err := ddlcorpus.ReadAnswers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	reports := make([][]string, len(releases))
	errs := make([]error, len(releases))
	var wg sync.WaitGroup
	for i, r := range releases {
		pin, err := enginetest.LoadPin(testcontainer.Pins, ddlcorpus.PinRole(r))
		if err != nil {
			t.Fatal(err)
		}
		root := pgsource.Tree(t, pin.Tag)
		wg.Add(1)
		go func() {
			defer wg.Done()
			name, forms, err := readSource(root)
			if err != nil {
				errs[i] = err
				return
			}
			ctx := context.Background()
			srv, err := testcontainer.Warm(ctx, pin, fmt.Sprintf("omni-ddl-try-%s-pg%d", slot, r), ddlcorpus.ServerSettings...)
			if err != nil {
				errs[i] = err
				return
			}
			rec, err := ddlcorpus.Try(ctx, c, srv, r, match, ddlcorpus.Options{Workers: 4, Name: name})
			if err != nil {
				errs[i] = fmt.Errorf("PostgreSQL %d: %w", r, err)
				return
			}
			recs[i] = rec
			reports[i] = ddlcorpus.TryReport(rec, func(op, site string) string { return tables[r].Credits(op, site) }, os.Getenv("OMNI_DDL_TRY_SHOW") != "")
			grammars[i] = forms
			// What a recording's fixture check would find (§7): an answer
			// the committed files hold that a changed fixture changes, which
			// keeps a recording from writing any release.
			fixture[i] = ddlcorpus.CheckFixture(c, ddlCorpus, old, rec)
		}()
	}
	wg.Wait()
	for i := range releases {
		if errs[i] != nil {
			t.Error(errs[i])
			continue
		}
		for _, p := range fixture[i] {
			t.Error(p)
		}
		if len(reports[i]) == 0 {
			t.Errorf("PostgreSQL %d: no case matches %q", releases[i], pattern)
		}
		for _, l := range reports[i] {
			if strings.Contains(l, "\n    FAILS ") {
				t.Error(l)
			} else {
				t.Log(l)
			}
		}
	}
	// The forms the tried success cases leave unset, which a trial of
	// every success case of an operation reads in full.
	if i := slices.Index(releases, ddlcorpus.Releases[len(ddlcorpus.Releases)-1]); i >= 0 && grammars[i] != nil {
		for _, p := range ddlcorpus.CheckForms(recs, grammars[i], exempt) {
			t.Log("form check: " + p)
		}
	}
	// What the tried cases leave of their groups: a trial of every case of
	// a group reads what a recording would.
	var done []*ddlcorpus.Recording
	for _, rec := range recs {
		if rec != nil {
			done = append(done, rec)
		}
	}
	cov := ddlcorpus.TryCoverage(done, tables, guards, waivers, outside)
	for _, p := range cov.Problems {
		t.Error(p)
	}
	for _, gc := range cov.Uncovered {
		t.Log("coverage: " + gc.Report())
	}
}

// checkDifferences classifies the differences between neighboring releases
// (design §8.2) and fails unless differences.txt holds them, or writes it.
func checkDifferences(t *testing.T, write bool) {
	tables, _, err := ddlcorpus.ReadTables(ddlOperations)
	if err != nil {
		t.Fatal(err)
	}
	eq, err := ddlcorpus.ReadEquivalences(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := ddlcorpus.Classify(ddlCorpus, tables, eq)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range eq.StaleChanges(ds) {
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
		t.Errorf("%s does not hold the differences the answers show; run go test ./pg/catalog -run '^TestDDLCorpus$' -update-differences and read the change", path)
	}
}

// ddlReleases are the releases a recording records.
func ddlReleases(t *testing.T) []int {
	v := os.Getenv("OMNI_DDL_RELEASES")
	switch v {
	case "":
		return []int{18}
	case "all":
		return ddlcorpus.Releases
	}
	var out []int
	for _, f := range strings.Split(v, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil {
			t.Fatalf("OMNI_DDL_RELEASES=%q: want release numbers separated by commas, or all", v)
		}
		out = append(out, n)
	}
	return out
}

// readSource reads what a recording needs from a release's source tree: a
// Namer for the sites its errors come from, and the forms each operation's
// grammar writes.
func readSource(root string) (ddlcorpus.Namer, map[string][]string, error) {
	sites, err := pgsource.Sites(root)
	if err != nil {
		return nil, nil, err
	}
	index := pgsource.NewIndex(sites)
	name := func(file string, line int, routine, message string) (string, bool) {
		s, ok := index.ResolveMessage(file, line, routine, message)
		return s.Name, ok
	}
	guards, err := pgsource.ReadGuards(filepath.Join(ddlOperations, "guards.tsv"))
	if err != nil {
		return nil, nil, err
	}
	table, err := pgsource.ReadTable(root, guards)
	if err != nil {
		return nil, nil, err
	}
	forms, err := pgsource.Forms(root, table.Operations)
	return name, forms, err
}

// checkCoverage runs the coverage check on the committed answers. A stale
// waiver, an answer showing what a guard says its operation cannot do, or
// an answer whose site is outside the inventory and not listed in
// outside.tsv fails it; the pairs left uncovered are reported, and fail nothing until
// batch 1 has covered its operations (design §10).
func checkCoverage(t *testing.T, c *ddlcorpus.Corpus) {
	tables, guards, err := ddlcorpus.ReadTables(ddlOperations)
	if err != nil {
		t.Fatal(err)
	}
	waivers, err := ddlcorpus.ReadWaivers(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	outside, err := ddlcorpus.ReadOutside(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	cov, err := ddlcorpus.CheckCoverage(c, ddlCorpus, tables, guards, waivers, outside)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cov.Problems {
		t.Error(p)
	}
	for _, gc := range cov.Uncovered {
		t.Log("coverage: " + gc.Report())
	}
}
