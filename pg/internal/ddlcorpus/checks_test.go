package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestCheckCasesStaleIndex: answers recorded on another fixture, or by
// another readout revision, fail a replay even when no case is left without
// an answer.
func TestCheckCasesStaleIndex(t *testing.T) {
	c := &Corpus{Fixture: []ddlcorpus.FixtureFile{{Name: "plain.sql", Text: "CREATE TABLE t_plain (a int);\n"}}}
	for _, tc := range []struct {
		name, header string
		want         []string
	}{
		{"current", fmt.Sprintf("# fixture %s readout %d\n", c.FixtureHash(), ReadoutRevision), nil},
		{"fixture", fmt.Sprintf("# fixture 0000000000000000 readout %d\n", ReadoutRevision), []string{"the fixture changed"}},
		{"readout", fmt.Sprintf("# fixture %s readout %d\n", c.FixtureHash(), ReadoutRevision-1), []string{"the readout changed"}},
		{"revision 1", fmt.Sprintf("# fixture %s\n", c.FixtureHash()), []string{"the readout changed"}},
		{"no answers", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.header != "" {
				if err := os.WriteFile(indexPath(dir), []byte(tc.header), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got := CheckCases(c, dir)
			if len(got) != len(tc.want) {
				t.Fatalf("CheckCases = %q, want problems starting %q", got, tc.want)
			}
			for i, w := range tc.want {
				if !strings.HasPrefix(got[i], w) {
					t.Errorf("problem %d = %q, want it to start %q", i, got[i], w)
				}
			}
		})
	}
}

// TestVerifyRecording: a verify run compares every file a recording writes
// for its release, not the statements' answers alone.
func TestVerifyRecording(t *testing.T) {
	const r = 18
	setup := []string{"CREATE TABLE t_x (a int)"}
	cases := []Generated{
		{ID: "at.a", Family: "at", Setup: setup, Statement: "ALTER TABLE t_x ADD COLUMN b int"},
		{ID: "at.b", Family: "at", Setup: setup, Statement: "ALTER TABLE t_x DROP COLUMN a"},
	}
	answer := func(g Generated, setupChange string) *Answer {
		return &Answer{Answer: ddlcorpus.Answer{Setup: g.Setup, Statement: g.Statement, SetupChanges: []string{setupChange}}}
	}
	recording := func(setupChange, baseline, detail string) *Recording {
		rec := &Recording{
			Release:  r,
			Pin:      enginetest.Pin{Role: "pg18", Image: "postgres:18.7-alpine", Tag: "REL_18_7"},
			Baseline: baseline,
			Objects:  newObjects([]Object{{Kind: "table", Path: "rel.t_plain", Detail: detail}}),
			Cases:    cases,
			Answers:  map[string]*Answer{},
		}
		for _, g := range cases {
			rec.Answers[g.ID] = answer(g, setupChange)
		}
		return rec
	}
	committed := recording("+ pg_class t_x\n", "pg_class t_plain\n", "")
	dir := t.TempDir()
	if err := WriteRelease(dir, committed); err != nil {
		t.Fatal(err)
	}
	old := newAnswers()
	if err := old.Merge(committed); err != nil {
		t.Fatal(err)
	}

	if got := VerifyRecording(dir, old, committed); len(got) != 0 {
		t.Fatalf("a recording verified against itself: %q", got)
	}
	for _, tc := range []struct {
		name string
		rec  *Recording
		want []string
	}{
		{"setup", recording("+ pg_class t_x relkind r\n", "pg_class t_plain\n", ""),
			[]string{"PostgreSQL 18 changes the catalogs with the setup of at.a otherwise"}},
		{"baseline", recording("+ pg_class t_x\n", "pg_class t_plain relkind r\n", ""),
			[]string{"PostgreSQL 18 writes " + filepath.Join(dir, "baseline", "pg18.txt") + " otherwise"}},
		{"objects", recording("+ pg_class t_x\n", "pg_class t_plain\n", "x"),
			[]string{"PostgreSQL 18 writes " + filepath.Join(dir, "objects", "pg18.tsv") + " otherwise"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := VerifyRecording(dir, old, tc.rec)
			if len(got) != len(tc.want) {
				t.Fatalf("VerifyRecording = %q, want problems starting %q", got, tc.want)
			}
			for i, w := range tc.want {
				if !strings.HasPrefix(got[i], w) {
					t.Errorf("problem %d = %q, want it to start %q", i, got[i], w)
				}
			}
		})
	}

	t.Run("answer", func(t *testing.T) {
		rec := recording("+ pg_class t_x\n", "pg_class t_plain\n", "")
		rec.Answers["at.b"].Code = "42703"
		got := VerifyRecording(dir, old, rec)
		if len(got) != 1 || !strings.HasPrefix(got[0], "PostgreSQL 18 answers at.b otherwise") {
			t.Fatalf("VerifyRecording = %q", got)
		}
	})
	t.Run("fewer cases", func(t *testing.T) {
		rec := recording("+ pg_class t_x\n", "pg_class t_plain\n", "")
		rec.Cases = cases[:1]
		got := VerifyRecording(dir, old, rec)
		if len(got) != 1 || !strings.Contains(got[0], "to at.b, which it no longer runs") {
			t.Fatalf("VerifyRecording = %q", got)
		}
	})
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
		old.Text[id] = map[string]string{}
		for _, r := range releases {
			old.Text[id][targetName(r)] = "answer"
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
