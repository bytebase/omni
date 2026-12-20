package ddlcorpus

import (
	"strings"
	"testing"
)

// TestCheckFormsNewestRelease pins where the form check reads a case's tree:
// from the newest release that ran it, held to the newest release's grammar.
func TestCheckFormsNewestRelease(t *testing.T) {
	const op = "AlterTable TABLE AT_SetStatistics"
	tree := func(num string) string {
		return `{QUERY :commandType 6 :utilityStmt {ALTERTABLESTMT :cmds ({ALTERTABLECMD :subtype 12 :num ` + num + `})}}`
	}
	ok := func(num string) *Answer { return &Answer{Changes: []string{"pg_attribute"}, Tree: tree(num)} }
	newest := Releases[len(Releases)-1]
	forms := map[string][]string{op: {"ALTERTABLECMD.num"}}
	// Both cases run on 17; only one on the newest. The other's range ends
	// at 17, so its tree on 17 counts, and the newest's tree of the first
	// counts rather than its 17 one, which sets nothing.
	r17 := &Recording{Release: newest - 1, Cases: []Generated{{ID: "a", Op: op}, {ID: "b", Op: op}},
		Answers: map[string]*Answer{"a": ok("0"), "b": ok("3")}}
	r18 := &Recording{Release: newest, Cases: []Generated{{ID: "a", Op: op}},
		Answers: map[string]*Answer{"a": ok("0")}}
	if p := CheckForms([]*Recording{r17, r18}, forms, nil); len(p) != 0 {
		t.Errorf("CheckForms reports %v; case b, newest on %d, sets the form", p, newest-1)
	}
	// Run where b's newest answer sets nothing: the form is missing.
	r18.Cases = append(r18.Cases, Generated{ID: "b", Op: op})
	r18.Answers["b"] = ok("0")
	if p := CheckForms([]*Recording{r17, r18}, forms, nil); len(p) != 1 || !strings.Contains(p[0], "ALTERTABLECMD.num") {
		t.Errorf("CheckForms reports %v, not the missing ALTERTABLECMD.num", p)
	}
	// Without the newest release there is nothing to hold the trees to.
	if p := CheckForms([]*Recording{r17}, forms, nil); len(p) != 0 {
		t.Errorf("CheckForms without %d reports %v", newest, p)
	}
}
