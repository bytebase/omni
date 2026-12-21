package ddlcorpus

import (
	"maps"
	"regexp"
	"slices"
	"testing"
)

// TestMergeSomeCases: a recording of some cases replaces their answers on
// its release and leaves every other answer, and each setup another case
// still runs there, as it was; a setup only the recorded cases ran there
// goes, and their new setups come in. A recording of every case replaces
// the release whole.
func TestMergeSomeCases(t *testing.T) {
	answer := func(setup []string, stmt string) *Answer {
		return &Answer{Setup: setup, Statement: stmt, SetupChanges: []string{"+ row of " + stmt + "\n"}}
	}
	oldSetup, newSetup, shared := []string{"DO $$ x $$"}, []string{"CREATE TYPE x"}, []string{"CREATE TABLE s ()"}
	base := func() *Answers {
		a := newAnswers()
		for _, c := range []struct {
			id, family string
			setup      []string
		}{
			{"f.asked", "f", oldSetup},
			{"f.shares", "f", shared},
			{"f.asked_shared", "f", shared},
			{"f.gone", "f", nil},
			{"g.other", "g", nil},
		} {
			a.Family[c.id] = c.family
			a.Text[c.id] = map[int]string{}
			for _, r := range []int{12, 18} {
				ans := answer(c.setup, "old "+c.id)
				a.Text[c.id][r] = ans.Text()
				if c.setup != nil {
					if a.Setups[c.family] == nil {
						a.Setups[c.family] = map[string]map[int]string{}
					}
					if a.Setups[c.family][setupKey(c.setup)] == nil {
						a.Setups[c.family][setupKey(c.setup)] = map[int]string{}
					}
					a.Setups[c.family][setupKey(c.setup)][r] = answer(c.setup, "old f.shares").SetupText()
				}
			}
		}
		return a
	}
	rec := &Recording{
		Release: 18,
		Match:   regexp.MustCompile(`^f\.(asked|asked_shared|gone)$`),
		Cases: []Generated{
			{ID: "f.asked", Family: "f", Setup: newSetup, Statement: "new f.asked"},
			{ID: "f.asked_shared", Family: "f", Setup: shared, Statement: "new f.asked_shared"},
		},
		Answers: map[string]*Answer{
			"f.asked":        answer(newSetup, "new f.asked"),
			"f.asked_shared": answer(shared, "new f.asked_shared"),
		},
	}
	// The shared setup changed the catalogs as it did for f.shares.
	rec.Answers["f.asked_shared"].SetupChanges = []string{"+ row of old f.shares\n"}

	a := base()
	if err := a.Merge(rec); err != nil {
		t.Fatal(err)
	}
	want := base()
	want.Text["f.asked"][18] = rec.Answers["f.asked"].Text()
	want.Text["f.asked_shared"][18] = rec.Answers["f.asked_shared"].Text()
	delete(want.Text["f.gone"], 18)
	delete(want.Setups["f"][setupKey(oldSetup)], 18)
	want.Setups["f"][setupKey(newSetup)] = map[int]string{18: rec.Answers["f.asked"].SetupText()}
	for id := range want.Text {
		if !maps.Equal(a.Text[id], want.Text[id]) {
			t.Errorf("%s: got %v, want %v", id, a.Text[id], want.Text[id])
		}
	}
	if !slices.Equal(slices.Sorted(maps.Keys(a.Text)), slices.Sorted(maps.Keys(want.Text))) {
		t.Errorf("cases: got %v, want %v", slices.Sorted(maps.Keys(a.Text)), slices.Sorted(maps.Keys(want.Text)))
	}
	for key, byRelease := range want.Setups["f"] {
		if !maps.Equal(a.Setups["f"][key], byRelease) {
			t.Errorf("setup %q: got %v, want %v", key, a.Setups["f"][key], byRelease)
		}
	}
	if len(a.Setups["f"]) != len(want.Setups["f"]) {
		t.Errorf("setups: got %d, want %d", len(a.Setups["f"]), len(want.Setups["f"]))
	}

	// A release that no longer runs a case asked for (its releases were
	// narrowed) loses the case's answer there, and the setup only it ran.
	a = base()
	if err := a.Merge(&Recording{Release: 12, Match: regexp.MustCompile(`^f\.asked$`)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.Text["f.asked"][12]; ok {
		t.Errorf("f.asked keeps its answer on 12, which no longer runs it")
	}
	if _, ok := a.Text["f.asked"][18]; !ok {
		t.Errorf("f.asked lost its answer on 18, which was not recorded")
	}
	if _, ok := a.Setups["f"][setupKey(oldSetup)][12]; ok {
		t.Errorf("the setup only f.asked ran keeps 12")
	}
	if !maps.Equal(a.Text["f.shares"], base().Text["f.shares"]) {
		t.Errorf("f.shares changed: %v", a.Text["f.shares"])
	}

	// The same cases recorded as every case of the release: the others lose
	// their answers there, and the setups only those cases ran.
	rec.Match = nil
	a = base()
	if err := a.Merge(rec); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"f.shares", "f.gone", "g.other"} {
		if _, ok := a.Text[id][18]; ok {
			t.Errorf("%s keeps an answer on 18 after a recording of every case", id)
		}
	}
	if _, ok := a.Setups["f"][setupKey(oldSetup)][18]; ok {
		t.Errorf("the old setup keeps 18 after a recording of every case")
	}
}

// TestCheckSelection: a recording of some cases is refused for each case it
// was not asked for that its release now runs or no longer runs, as when a
// new case displaces another case's mutation, and not for one it runs as
// before or one another release runs.
func TestCheckSelection(t *testing.T) {
	old := newAnswers()
	for id, releases := range map[string][]int{
		"f.asked":           {18},
		"f.kept":            {18},
		"f.kept/mutation:x": {18},
		"f.other_release":   {12},
	} {
		old.Text[id] = map[int]string{}
		for _, r := range releases {
			old.Text[id][r] = "answer"
		}
	}
	rec := &Recording{
		Release: 18,
		Match:   regexp.MustCompile(`^f\.asked$`),
		Cases:   []Generated{{ID: "f.asked"}},
		Unasked: []string{"f.kept", "f.new/mutation:y"},
	}
	got := CheckSelection(old, rec)
	want := []string{
		"PostgreSQL 18 no longer runs f.kept/mutation:x, which the recording was not asked for: ask for it too",
		"PostgreSQL 18 now runs f.new/mutation:y, which the recording was not asked for: ask for it too",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	rec.Match, rec.Unasked = nil, nil
	if got := CheckSelection(old, rec); got != nil {
		t.Errorf("a recording of every case: got %q", got)
	}
}
