package catalog

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mssql/internal/ddlcorpus"
)

// ddlGrammar is the file of forms/ that holds every form in scope; the others
// hold those a release's cases take.
const ddlGrammar = "grammar"

// TestDDLCorpusForms holds the cases to the grammar: each form of the
// statements grammar.tsv names, as the syntax tree of ScriptDOM has it, is
// taken by a case of some release, or grammar.tsv says why none takes it. The
// tree is one for every release, so a form that only a newer one has is asked
// of that one alone.
//
// A recording (OMNI_RECORD=1) reads the forms again, with ScriptDOM and no SQL
// Server: after a change of a case, of the scope or of ScriptDOM's version.
func TestDDLCorpusForms(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := enginecorpus.LoadScope(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	// A file of forms names in its first line the hash of what it was read
	// from.
	type read struct {
		name, hash string
		forms      func(f *ddlcorpus.Forms) (string, error)
	}
	hash, err := ddlcorpus.ScopeHash(scope)
	if err != nil {
		t.Fatal(err)
	}
	reads := []read{{ddlGrammar, hash, (*ddlcorpus.Forms).All}}
	for _, tg := range ddlcorpus.Targets {
		if tg.Profile != "ci" {
			continue
		}
		cases, err := c.TargetCases(tg)
		if err != nil {
			t.Errorf("%s: %v", tg, err)
			continue
		}
		hash, err := ddlcorpus.FormsHash(scope, cases)
		if err != nil {
			t.Fatal(err)
		}
		reads = append(reads, read{tg.Release.String(), hash, func(f *ddlcorpus.Forms) (string, error) { return f.Of(tg.Release, cases) }})
	}
	header := func(r read) string {
		what := "each form a case of SQL Server " + r.name + " takes, and the first case that takes it"
		if r.name == ddlGrammar {
			what = "each form of the statements in scope, as ScriptDOM's syntax tree has them"
		}
		return fmt.Sprintf("# %s. Read from %s by mssql/catalog's TestDDLCorpusForms.\n", what, r.hash)
	}
	if enginetest.Recording(t) {
		f, err := ddlcorpus.NewForms(t.Context(), scope)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		for _, r := range reads {
			text, err := r.forms(f)
			if err != nil {
				t.Fatal(err)
			}
			if enginetest.Verifying(t) {
				if b, err := os.ReadFile(enginecorpus.TargetFile(ddlCorpus, "forms", r.name)); err != nil || string(b) != header(r)+text {
					t.Errorf("forms/%s.txt is not what ScriptDOM says", r.name)
				}
				continue
			}
			if err := enginecorpus.WriteTargetFile(ddlCorpus, "forms", r.name, header(r), text); err != nil {
				t.Fatal(err)
			}
		}
	}
	reached := map[string]bool{}
	var grammar map[string]bool
	for _, r := range reads {
		b, err := os.ReadFile(enginecorpus.TargetFile(ddlCorpus, "forms", r.name))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), header(r)) {
			t.Errorf("forms/%s.txt was read from other statements or another scope: OMNI_RECORD=1 go test ./mssql/catalog/ -run '^TestDDLCorpusForms$' -count=1", r.name)
			continue
		}
		forms := enginecorpus.ParseForms(string(b))
		if r.name == ddlGrammar {
			grammar = forms
			continue
		}
		for f := range forms {
			reached[f] = true
		}
	}
	if t.Failed() {
		return
	}
	var asked []string
	for f := range grammar {
		if scope.Exempt[f] == "" {
			asked = append(asked, f)
		}
	}
	slices.Sort(asked)
	for _, p := range enginecorpus.CheckForms("SQL Server", asked, reached, func(f string) bool { return grammar[f] }) {
		t.Error(p)
	}
	for f := range scope.Exempt {
		switch {
		case !grammar[f]:
			t.Errorf("grammar.tsv: %s is no form of the statements in scope", f)
		case reached[f]:
			t.Errorf("grammar.tsv: %s is exempt, and a case takes it", f)
		}
	}
	t.Logf("%d forms, %d of them exempt, %d taken by a case", len(grammar), len(scope.Exempt), len(reached))
}
