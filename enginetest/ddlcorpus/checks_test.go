package ddlcorpus

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestVerifyRecording: a verify run is held to every file a recording
// writes, and a recording of some cases to those cases' answers alone.
func TestVerifyRecording(t *testing.T) {
	target := Target{Release: MustVersion("8.0.46"), Profile: "lctn0"}
	name := target.String()
	objects, err := NewObjects(&Dialect{Kinds: []Kind{{Name: "database"}, {Name: "table", Holder: InContainer}}}, []FixtureObject{{Kind: "database", Path: "rel"}, {Kind: "table", Path: "rel.t_plain", Detail: "BASE TABLE InnoDB"}})
	if err != nil {
		t.Fatal(err)
	}
	recording := func() *Recording {
		return &Recording{
			Target:   target,
			Baseline: "schemata  rel\n",
			Objects:  objects,
			Cases: []Generated{
				{ID: "col.add", Family: "alter_column", Statement: "ALTER TABLE rel.t_plain ADD COLUMN x INT"},
				{ID: "col.drop", Family: "alter_column", Setup: []string{"ALTER TABLE rel.t_plain ADD COLUMN y INT"}, Statement: "ALTER TABLE rel.t_plain DROP COLUMN y"},
			},
			Answers: map[string]*Answer{
				"col.add": {Statement: "ALTER TABLE rel.t_plain ADD COLUMN x INT", Changes: []string{"+ columns  rel.t_plain.x"}},
				"col.drop": {Setup: []string{"ALTER TABLE rel.t_plain ADD COLUMN y INT"}, Statement: "ALTER TABLE rel.t_plain DROP COLUMN y",
					SetupChanges: []string{"+ columns  rel.t_plain.y"}},
			},
			Forms: map[string][]string{"col.add": {"alter_list_item#1"}},
		}
	}
	dir := t.TempDir()
	committed := recording()
	old, err := ReadAnswers(dir, []string{name}, "a test")
	if err != nil {
		t.Fatal(err)
	}
	var cases []Recorded
	for _, g := range committed.Cases {
		cases = append(cases, Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: committed.Answers[g.ID]})
	}
	if err := old.Merge(name, cases); err != nil {
		t.Fatal(err)
	}
	for kind, text := range map[string]string{"baseline": committed.Baseline, "objects": objects.Text(), "forms": FormsText(committed)} {
		if err := WriteTargetFile(dir, kind, name, "# header\n", text); err != nil {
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
			r.Answers["col.add.after"] = &Answer{}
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

// TestIntentWarning: an intent may name a warning beside its outcome, by
// its code and words of its text, which the replay reads back from the answer
// file as the recording saw it.
func TestIntentWarning(t *testing.T) {
	refused := &Answer{Code: "1005", Message: "Can't create table", Notes: []string{
		"warning: 150 Create table rel.x with foreign key failed.\n          Referenced table rel.p not found in the data dictionary",
		"warning: 1215 Cannot add foreign key constraint"}}
	accepted := &Answer{Notes: []string{"warning: 1681 Integer display width is deprecated", "note: 1051 Unknown table"}}
	for _, tc := range []struct {
		want string
		a    *Answer
		met  bool
	}{
		{"error 1005", refused, true},
		{"error 1005 warning 150 not found in the data dictionary", refused, true},
		{"error 1005 warning 150", refused, true},
		{"error 1005 warning 1215 Cannot add", refused, true},
		{"error 1005 warning 150 no index in the referenced table", refused, false},
		{"error 1005 warning 15", refused, false},
		{"error 1050 warning 150", refused, false},
		{"success warning 1681", accepted, true},
		{"success warning 1051", accepted, false},
		{"success", accepted, true},
		{"refused warning 1681", accepted, false},
	} {
		for from, a := range map[string]*Answer{"the recording": tc.a, "the answer file": answerOf(tc.a.Text())} {
			if p := intentProblem(tc.want, a); (p == "") != tc.met {
				t.Errorf("%q from %s: %q, want met %v", tc.want, from, p, tc.met)
			}
		}
	}
}

// TestPartialTarget: a target held to another runs the cases as written and
// keeps the answers that differ, whichever of the two is recorded first, and
// a case it never ran is told from one it answered alike.
func TestPartialTarget(t *testing.T) {
	const full, part = "10.7.8", "10.8.8"
	in, err := ParseIntent("success")
	if err != nil {
		t.Fatal(err)
	}
	d := testDialect()
	c := &Corpus{Dir: t.TempDir(), Dialect: func(Target) *Dialect { return d }, Against: map[string]string{part: full},
		Targets: []Target{{Release: MustVersion(full)}, {Release: MustVersion(part)}},
		Families: []*Family{{Name: "f", Cases: []Case{
			{ID: "alike", Intent: in, Setup: "CREATE TABLE rel.a (a INT)", Statement: "DROP TABLE {rel.t}"},
			{ID: "changed", Statement: "ALTER TABLE rel.t FORCE"},
			{ID: "builds", Setup: "CREATE TABLE rel.b (a INT)", Statement: "DROP TABLE rel.b"},
		}}}}
	objs, err := NewObjects(d, slices.Clone(testObjects))
	if err != nil {
		t.Fatal(err)
	}
	// record is what a target answers: the full one names each refusal's
	// site, and the other says something else to "changed" and to what the
	// setup of "builds" did.
	record := func(tg Target) *Recording {
		cases, err := c.Generate(tg, objs)
		if err != nil {
			t.Fatal(err)
		}
		rec := &Recording{Target: tg, Objects: objs, Cases: cases, Answers: map[string]*Answer{}}
		partial := tg.String() == part
		for _, g := range cases {
			a := &Answer{Setup: g.Setup, Statement: g.Statement}
			if len(g.Setup) > 0 {
				written, _, _ := strings.Cut(g.ID, "/")
				a.SetupChanges = []string{"+ tables  " + written + "\n"}
			}
			switch {
			case g.ID == "changed" && partial:
				a.Code, a.Message = "1005", "no"
			case g.ID == "builds" && partial:
				a.SetupChanges = []string{"+ tables  builds, otherwise\n"}
			case g.Mutation:
				a.Code, a.Message = "1051", "missing"
			}
			rec.Answers[g.ID] = a
		}
		if !partial {
			rec.Answers["changed"].Code, rec.Answers["changed"].Message, rec.Answers["changed"].Site = "1031", "refused", "check"
		}
		return rec
	}
	merge := func(ans *Answers, rec *Recording) {
		var cases []Recorded
		for _, g := range rec.Cases {
			cases = append(cases, Recorded{ID: g.ID, Family: g.Family, Setup: g.Setup, Answer: rec.Answers[g.ID]})
		}
		if err := ans.Merge(rec.Target.String(), cases); err != nil {
			t.Fatal(err)
		}
	}
	fullRec, partRec := record(c.Targets[0]), record(c.Targets[1])
	if len(partRec.Cases) != 3 || len(fullRec.Cases) <= 3 {
		t.Fatalf("%d and %d cases, want the 3 written alone on %s", len(fullRec.Cases), len(partRec.Cases), part)
	}
	for _, name := range []string{full, part} {
		if err := WriteTargetFile(c.Dir, "objects", name, "# header\n", objs.Text()); err != nil {
			t.Fatal(err)
		}
	}
	var index string
	for _, order := range [][]*Recording{{fullRec, partRec}, {partRec, fullRec}} {
		ans := NewAnswers([]string{full, part}, "a test")
		ans.Against = c.Against
		for _, rec := range order {
			merge(ans, rec)
		}
		if err := ans.Write(c.Dir); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(c.Dir, "index.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if index != "" && string(b) != index {
			t.Errorf("the order of the recordings changed the index:\n%s\nand\n%s", index, b)
		}
		index = string(b)
	}
	for _, want := range []string{
		"# 10.8.8 holds the answers that differ from 10.7.8's; = is a case it answered as 10.7.8 did.\n",
		"\nalike\tok A\t=\n", "\nchanged\t1031 A\t1005 B\n", "\nbuilds\tok A\tok A\n", "\nalike/case:rel.t\t1051 A\t\n",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("the index lacks %q:\n%s", want, index)
		}
	}

	ans, err := ReadAnswers(c.Dir, []string{full, part}, "a test")
	if err != nil {
		t.Fatal(err)
	}
	ans.Against = c.Against
	if got := CheckCases(c, ans); len(got) > 0 {
		t.Errorf("problems: %q", got)
	}
	if got := VerifyRecording(c.Dir, ans, partRec, func(string) bool { return true }); len(got) != 0 {
		t.Errorf("verify of what was recorded: %q", got)
	}

	// The full target answers a case otherwise when it records again: the
	// other's answer, which was the old one, is written out.
	again := record(c.Targets[0])
	again.Answers["alike"].Lines = []string{"rows affected: 1"}
	old, _ := ans.Answer("alike", part)
	merge(ans, again)
	if got := ans.Text["alike"][part]; ans.Same["alike"][part] || got != old {
		t.Errorf("alike on %s: %q, want its old answer %q", part, got, old)
	}
	if got := ans.Setups["f"][SetupKeyOf(old)][part]; got != "changes: 1 rows\n+ tables  alike\n" {
		t.Errorf("the setup of alike on %s: %q", part, got)
	}

	// A case added since is one the target never ran.
	c.Families[0].Cases = append(c.Families[0].Cases, Case{ID: "new", Statement: "DROP TABLE rel.other"})
	merge(ans, record(c.Targets[0]))
	if got := CheckCases(c, ans); !slices.Contains(got, part+": new has no answer; record it") {
		t.Errorf("a case %s never ran: %q", part, got)
	}
}
