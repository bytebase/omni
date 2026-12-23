package ddlcorpus

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestVerifyRecording: a verify run is held to every file a recording
// writes, and a recording of some cases to those cases' answers alone.
func TestVerifyRecording(t *testing.T) {
	target := ddlcorpus.Target{Release: ddlcorpus.MustVersion("8.0.46"), Profile: "lctn0"}
	name := target.String()
	objects := newObjects([]Object{{Kind: "database", Path: "rel"}, {Kind: "table", Path: "rel.t_plain", Detail: "BASE TABLE InnoDB"}})
	recording := func() *Recording {
		return &Recording{
			Target:   target,
			Baseline: "schemata  rel\n",
			Objects:  objects,
			Cases: []Generated{
				{ID: "col.add", Family: "alter_column", Statement: "ALTER TABLE rel.t_plain ADD COLUMN x INT"},
				{ID: "col.drop", Family: "alter_column", Setup: []string{"ALTER TABLE rel.t_plain ADD COLUMN y INT"}, Statement: "ALTER TABLE rel.t_plain DROP COLUMN y"},
			},
			Answers: map[string]*ddlcorpus.Answer{
				"col.add": {Statement: "ALTER TABLE rel.t_plain ADD COLUMN x INT", Changes: []string{"+ columns  rel.t_plain.x"}},
				"col.drop": {Setup: []string{"ALTER TABLE rel.t_plain ADD COLUMN y INT"}, Statement: "ALTER TABLE rel.t_plain DROP COLUMN y",
					SetupChanges: []string{"+ columns  rel.t_plain.y"}},
			},
			Forms: map[string][]string{"col.add": {"alter_list_item#1"}},
		}
	}
	dir := t.TempDir()
	committed := recording()
	old, err := ddlcorpus.ReadAnswers(dir, []string{name}, "a test")
	if err != nil {
		t.Fatal(err)
	}
	var cases []ddlcorpus.Recorded
	for _, g := range committed.Cases {
		cases = append(cases, ddlcorpus.Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: committed.Answers[g.ID]})
	}
	if err := old.Merge(name, cases); err != nil {
		t.Fatal(err)
	}
	for kind, text := range map[string]string{"baseline": committed.Baseline, "objects": objects.Text(), "forms": FormsText(committed)} {
		if err := ddlcorpus.WriteTargetFile(dir, kind, name, "# header\n", text); err != nil {
			t.Fatal(err)
		}
	}
	if got := VerifyRecording(dir, old, committed, nil); len(got) != 0 {
		t.Fatalf("VerifyRecording of what was committed = %q", got)
	}
	for _, tc := range []struct {
		name   string
		change func(*Recording)
		want   string
	}{
		{"answer", func(r *Recording) { r.Answers["col.add"].Notes = []string{"warning: 1681 deprecated"} }, name + ": col.add is answered otherwise"},
		{"setup", func(r *Recording) { r.Answers["col.drop"].SetupChanges = nil }, name + ": the setup of col.drop changes the schema otherwise"},
		{"new case", func(r *Recording) {
			r.Cases = append(r.Cases, Generated{ID: "col.add.after", Family: "alter_column"})
			r.Answers["col.add.after"] = &ddlcorpus.Answer{}
		}, name + ": col.add.after is answered, but the answer files hold no answer"},
		{"case gone", func(r *Recording) { r.Cases = r.Cases[:1] }, name + ": the answer files hold an answer of col.drop"},
		{"baseline", func(r *Recording) { r.Baseline = "schemata  other\n" }, name + ": baseline/"},
		{"forms", func(r *Recording) { r.Forms = nil }, name + ": forms/"},
	} {
		rec := recording()
		tc.change(rec)
		got := VerifyRecording(dir, old, rec, nil)
		if !slices.ContainsFunc(got, func(p string) bool { return strings.HasPrefix(p, tc.want) }) {
			t.Errorf("%s: VerifyRecording = %q, want a problem starting %q", tc.name, got, tc.want)
		}
	}
	// A recording of some cases checks their answers and nothing it was
	// not asked for.
	some := recording()
	some.Cases = some.Cases[:1]
	some.Baseline = "anything"
	asked := func(id string) bool { return id == "col.add" }
	if got := VerifyRecording(dir, old, some, asked); len(got) != 0 {
		t.Errorf("VerifyRecording of col.add alone = %q", got)
	}
	some.Answers["col.add"].Code = "1060"
	if got := VerifyRecording(dir, old, some, asked); len(got) != 1 {
		t.Errorf("VerifyRecording of a changed col.add alone = %q, want one problem", got)
	}
}
