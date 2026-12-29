package catalog

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/compat"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mssql/internal/ddlcorpus"
)

// TestDDLCorpusPairs holds the corpus's answers to its coverage list: every
// error code that inventory.tsv expects of an operation is reached by a case
// of it, was tried there, or is waived, on each release. pairs/<release>.tsv
// keeps how each is settled, and is written with -update-compat.
func TestDDLCorpusPairs(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	cover, err := ddlcorpus.LoadCoverage(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	byRelease := map[string]map[string][]enginecorpus.Generated{}
	for _, tg := range ddlcorpus.Targets {
		if _, ok := answers.On[tg.String()]; !ok {
			continue
		}
		cases, err := c.TargetCases(tg)
		if err != nil {
			t.Fatal(err)
		}
		if byRelease[tg.Release.String()] == nil {
			byRelease[tg.Release.String()] = map[string][]enginecorpus.Generated{}
		}
		byRelease[tg.Release.String()][tg.String()] = cases
	}
	for _, rel := range slices.Sorted(maps.Keys(byRelease)) {
		pairs, problems := cover.Settle(c, enginecorpus.MustVersion(rel), byRelease[rel], answers)
		for _, p := range problems {
			t.Errorf("%s: %s", rel, p)
		}
		count := map[string]int{}
		var open []string
		for k, s := range pairs {
			count[s.How]++
			if s.How == "open" {
				open = append(open, fmt.Sprintf("%s %s: %s", k.Code, k.Operation, s.Note))
			}
		}
		t.Logf("%s: %d pairs: %d reached, %d tried, %d waived, %d open", rel, len(pairs), count["reached"], count["tried"], count["waived"], count["open"])
		if len(open) > 0 {
			slices.Sort(open)
			t.Errorf("%s: %d pairs are open:\n\t%s", rel, len(open), strings.Join(open, "\n\t"))
		}
		text := ddlcorpus.PairsText(pairs)
		switch old := enginecorpus.ReadTargetFile(ddlCorpus, "pairs", rel); {
		case old == text:
		case compat.Updating():
			header := fmt.Sprintf("# SQL Server %s: how each expected pair of an operation and a code is settled. columns: operation, code, states, how, case, note\n", rel)
			if err := enginecorpus.WriteTargetFile(ddlCorpus, "pairs", rel, header, text); err != nil {
				t.Fatal(err)
			}
		default:
			t.Errorf("pairs/%s.txt is not what the answers say: go test ./mssql/catalog -run '^TestDDLCorpusPairs$' -update-compat", rel)
		}
	}
	for _, id := range cover.Unanswered() {
		t.Errorf("aims.tsv: no case answers as %s", id)
	}
}
