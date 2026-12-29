package catalog

import (
	"testing"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/tidb/internal/ddlcorpus"
)

// TestDDLSites holds the corpus's answers to the places in each release's
// source that raise an error (testdata/exec/sites, README.md's "Error
// sites"), as enginecorpus.Sites says. A recording reads each release's
// source from the tarball sources.tsv names.
func TestDDLSites(t *testing.T) {
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := enginecorpus.LoadScope(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	releases := make([]enginecorpus.Version, len(ddlcorpus.Targets))
	for i, tg := range ddlcorpus.Targets {
		releases[i] = tg.Release
	}
	sites := &enginecorpus.Sites{
		Dir: ddlCorpus, Releases: releases, Engine: "TiDB", Scope: "grammar.tsv's rules",
		Read: func(t testing.TB, release enginecorpus.Version) ([]enginecorpus.SiteRow, error) {
			return ddlcorpus.ReadSites(t, tidbSources, release, scope)
		},
		Frame: ddlcorpus.SiteFrame, Waivers: ddlcorpus.WaiverClasses,
	}
	sites.Check(t, answers)
}
