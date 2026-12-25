package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/enginetest/mysqlsource"
	"github.com/bytebase/omni/mysql/internal/ddlcorpus"
)

// TestDDLSites holds the corpus's answers to the places in each release's
// source that raise an error (testdata/exec/sites, README.md's "Error
// sites"): every site of inventory.tsv's scope is one a case's answer
// names, or waivers.tsv waives it, and every site an answer names is one
// the file lists. A recording (OMNI_RECORD=1) reads each release's source
// again, from the tarball sources.tsv names, and writes its sites file; a
// verify run (OMNI_RECORD=verify) reads it, fails where the committed file
// differs, and replays.
func TestDDLSites(t *testing.T) {
	inv, err := ddlcorpus.LoadInventory(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	old, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	if enginetest.Recording(t) {
		scope, err := enginecorpus.LoadScope(ddlCorpus)
		if err != nil {
			t.Fatal(err)
		}
		var used []map[int]bool
		for _, release := range ddlcorpus.SiteReleases() {
			root := mysqlsource.Tree(t, mysqlSources, "mysql-"+release.String()+".tar.gz")
			sites, err := mysqlsource.Inventory(root, func(string) bool { return true })
			if err != nil {
				t.Fatal(err)
			}
			src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ddlcorpus.GrammarFile)))
			if err != nil {
				t.Fatal(err)
			}
			g, err := grammar.ReadBisonRules(string(src))
			if err != nil {
				t.Fatalf("%s %s: %v", release, ddlcorpus.GrammarFile, err)
			}
			forms, _ := scope.Forms(g)
			rules := map[string]bool{}
			for _, f := range forms {
				rule, _, _ := strings.Cut(f, ":")
				rules[rule] = true
			}
			rows, dropped, u := ddlcorpus.SiteRows(sites, inv, rules, ddlcorpus.AnsweredSites(old, release))
			used = append(used, u)
			text := ddlcorpus.SitesText(release.String(), rows, dropped)
			path := ddlcorpus.SitesFile(ddlCorpus, release)
			if enginetest.Verifying(t) {
				// A verify run writes nothing: the committed file must be
				// what the source gives now, and the replay below then
				// holds the answers to it.
				b, err := os.ReadFile(path)
				switch {
				case err != nil:
					t.Errorf("%s: %v: record it", release, err)
				case string(b) != text:
					t.Errorf("sites/%s.tsv is not what the source gives now: record it again\n%s", release, enginecorpus.LineDiff(string(b), text))
				}
				continue
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %d sites in scope", release, len(rows))
		}
		for _, p := range ddlcorpus.UnusedInventory(inv, used...) {
			t.Error(p)
		}
		if !enginetest.Verifying(t) {
			return
		}
	}
	waivers, err := enginecorpus.LoadWaivers(ddlCorpus, ddlcorpus.WaiverClasses)
	if err != nil {
		t.Fatal(err)
	}
	took := map[int]bool{}
	checked := 0
	for _, release := range ddlcorpus.SiteReleases() {
		answered := ddlcorpus.AnsweredSites(old, release)
		b, err := os.ReadFile(ddlcorpus.SitesFile(ddlCorpus, release))
		if os.IsNotExist(err) {
			if len(answered) > 0 {
				t.Errorf("%s: no sites file; record it", release)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		rows, err := ddlcorpus.ParseSites(string(b))
		if err != nil {
			t.Fatalf("sites/%s.tsv: %v", release, err)
		}
		checked++
		for _, p := range ddlcorpus.CheckSites(release, rows, answered, waivers, took) {
			t.Error(p)
		}
	}
	if checked == len(ddlcorpus.SiteReleases()) {
		for _, p := range enginecorpus.UnusedWaivers(waivers, took) {
			t.Error(p)
		}
	}
}
