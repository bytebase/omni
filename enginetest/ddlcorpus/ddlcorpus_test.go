package ddlcorpus

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRange(t *testing.T) {
	for _, c := range []struct {
		r    string
		v    string
		want bool
	}{
		{"", "5.7.16", true},
		{"8.0.16+", "8.0.16", true},
		{"8.0.16+", "8.0.15", false},
		{"8.0.16+", "8.4.0", true},
		{"8.0", "8.0.46", true},
		{"8.0", "8.4.0", false},
		{"5.7-8.0.28", "8.0.28", true},
		{"5.7-8.0.28", "8.0.29", false},
		{"5.7-8.0.28", "5.7.44", true},
		{"-8.0.11", "5.7.44", true},
		{"12+", "18", true},
		// One fix in three release lines: each from a patch of its own.
		{"10.11.12-10.11, 11.4.6-11.4, 11.8.2+", "10.11.11", false},
		{"10.11.12-10.11, 11.4.6-11.4, 11.8.2+", "10.11.19", true},
		{"10.11.12-10.11, 11.4.6-11.4, 11.8.2+", "11.4.2", false},
		{"10.11.12-10.11, 11.4.6-11.4, 11.8.2+", "11.4.13", true},
		{"10.11.12-10.11, 11.4.6-11.4, 11.8.2+", "11.5.2", false},
		{"10.11.12-10.11,11.4.6-11.4,11.8.2+", "12.3.4", true},
	} {
		r, err := ParseRange(c.r)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Has(MustVersion(c.v)); got != c.want {
			t.Errorf("%q has %s: got %v", c.r, c.v, got)
		}
		if back, _ := ParseRange(r.String()); back.String() != r.String() {
			t.Errorf("%q writes as %q, which reads back as %q", c.r, r, back)
		}
	}
	for _, bad := range []string{"8.0.29-8.0.11", "10.11.12-10.10", "10.11.12-10.11, 8.0.29-8.0.11", "8.0,", "8.0, , 9"} {
		if r, err := ParseRange(bad); err == nil {
			t.Errorf("%q parsed as %q", bad, r)
		}
	}
}

func TestIntent(t *testing.T) {
	in, err := ParseIntent("8.0.16+ success | 5.7@lctn0 error 1146 | @lctn1,lctn2 error 1050 | error 1064")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ target, want string }{
		{"8.0.46/lctn1", "success"},
		{"5.7.44/lctn0", "error 1146"},
		{"5.7.44/lctn2", "error 1050"},
		{"8.0.11/lctn0", "error 1064"},
	} {
		tg, err := ParseTarget(c.target)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.At(tg); got != c.want {
			t.Errorf("%s: got %q, want %q", c.target, got, c.want)
		}
	}
	// A scope that opens with its upper bound holds every release up to it.
	in, err = ParseIntent("-8.0.12 error 1064 | 8.0.28-8.0.32 crash | success")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ target, want string }{
		{"5.7.16/lctn0", "error 1064"},
		{"8.0.12/lctn0", "error 1064"},
		{"8.0.13/lctn0", "success"},
		{"8.0.30/lctn0", "crash"},
		{"9.7.4/lctn0", "success"},
	} {
		tg, err := ParseTarget(c.target)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.At(tg); got != c.want {
			t.Errorf("%s: got %q, want %q", c.target, got, c.want)
		}
	}
}

// TestIntentSpans: a scope of several release spans, with and without
// profiles.
func TestIntentSpans(t *testing.T) {
	in, err := ParseIntent("10.11.12-10.11, 11.4.6-11.4, 11.8.2+ error 4031 | 10.11,11.4@lctn1 error 1025 | success")
	if err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]string{
		"10.7.8/lctn1": "success", "10.11.2/lctn0": "success", "10.11.2/lctn1": "error 1025", "10.11.19/lctn1": "error 4031",
		"11.4.2/lctn1": "error 1025", "11.8.8/lctn0": "error 4031", "12.3.4/lctn2": "error 4031",
	} {
		tg, err := ParseTarget(target)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.At(tg); got != want {
			t.Errorf("%s: got %q, want %q", target, got, want)
		}
	}
	if _, err := ParseIntent("10.11.12-10.11, 11.4+ success | 11.8.2+, 10.11.13 error 1"); err == nil {
		t.Error("a part whose every span an earlier part covers was taken")
	}
	if _, err := ParseIntent("10.11.12-10.11, 11.4+ success | 11.8.2+, 10.11.2 error 1"); err != nil {
		t.Errorf("a part with a span no earlier part covers: %v", err)
	}
}

func TestAnswersRoundTrip(t *testing.T) {
	dir := t.TempDir()
	targets := []string{"8.0.46/lctn0", "8.0.46/lctn1"}
	a, err := ReadAnswers(dir, targets, "a test")
	if err != nil {
		t.Fatal(err)
	}
	ok := &Answer{Setup: []string{"CREATE TABLE t (a INT)"}, Statement: "ALTER TABLE t\nADD b INT", Lines: []string{"rows affected: 0"},
		Changes: []string{"+ columns  t.b\n      TYPE = int\n"}, SetupChanges: []string{"+ tables  t\n"}}
	refused := &Answer{Statement: "ALTER TABLE T ADD b INT", Code: "1146", Site: "get_table_share", File: "sql_base.cc", Message: "Table 'T' doesn't exist"}
	if err := a.Merge(targets[0], []Recorded{{ID: "x.ok", Family: "f", Setup: ok.Setup, Answer: ok}, {ID: "x.case", Family: "f", Answer: refused}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Merge(targets[1], []Recorded{{ID: "x.ok", Family: "f", Setup: ok.Setup, Answer: ok}, {ID: "x.case", Family: "f", Answer: ok}}); err != nil {
		t.Fatal(err)
	}
	a.On[targets[0]] = RecordedOn{Fixture: "0123456789abcdef", Readout: 1}
	a.On[targets[1]] = RecordedOn{Fixture: "fedcba9876543210", Readout: 2}
	if err := a.Write(dir); err != nil {
		t.Fatal(err)
	}
	b, err := ReadAnswers(dir, targets, "a test")
	if err != nil {
		t.Fatal(err)
	}
	if b.On[targets[0]] != a.On[targets[0]] || b.On[targets[1]] != a.On[targets[1]] || len(b.Text) != 2 {
		t.Fatalf("read back %+v", b)
	}
	for id, byTarget := range a.Text {
		for tg, text := range byTarget {
			if b.Text[id][tg] != text {
				t.Errorf("%s on %s reads back as\n%s\nnot\n%s", id, tg, b.Text[id][tg], text)
			}
		}
	}
	if got, want := b.Setups["f"][SetupKey(ok.Setup)][targets[1]], ok.SetupText(); got != want {
		t.Errorf("setup reads back as %q, not %q", got, want)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "x.case\t1146 A\tok B\n"; !strings.Contains("\n"+string(index), "\n"+want) {
		t.Errorf("index.tsv lacks %q:\n%s", want, index)
	}
}

// TestMergeSome: a recording of some cases replaces their answers on its
// target and leaves every other answer, and each setup another case still
// runs there, as it was; a setup only the recorded cases ran there goes,
// and their new setups come in. A recording of every case replaces the
// target whole.
func TestMergeSome(t *testing.T) {
	answer := func(setup []string, stmt string) *Answer {
		return &Answer{Setup: setup, Statement: stmt, SetupChanges: []string{"+ row of " + stmt + "\n"}}
	}
	oldSetup, newSetup, shared := []string{"DO $$ x $$"}, []string{"CREATE TYPE x"}, []string{"CREATE TABLE s ()"}
	targets := []string{"12", "18"}
	base := func() *Answers {
		a := NewAnswers(targets, "a test")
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
			a.Text[c.id] = map[string]string{}
			for _, tg := range targets {
				a.Text[c.id][tg] = answer(c.setup, "old "+c.id).Text()
				if c.setup != nil {
					if a.Setups[c.family] == nil {
						a.Setups[c.family] = map[string]map[string]string{}
					}
					if a.Setups[c.family][SetupKey(c.setup)] == nil {
						a.Setups[c.family][SetupKey(c.setup)] = map[string]string{}
					}
					a.Setups[c.family][SetupKey(c.setup)][tg] = answer(c.setup, "old f.shares").SetupText()
				}
			}
		}
		return a
	}
	asked := regexp.MustCompile(`^f\.(asked|asked_shared|gone)$`).MatchString
	askedAnswer := answer(newSetup, "new f.asked")
	// The shared setup changed the schema as it did for f.shares.
	sharedAnswer := answer(shared, "new f.asked_shared")
	sharedAnswer.SetupChanges = []string{"+ row of old f.shares\n"}
	cases := []Recorded{
		{ID: "f.asked", Family: "f", Setup: newSetup, Answer: askedAnswer},
		{ID: "f.asked_shared", Family: "f", Setup: shared, Answer: sharedAnswer},
	}

	a := base()
	if err := a.MergeSome("18", cases, asked); err != nil {
		t.Fatal(err)
	}
	want := base()
	want.Text["f.asked"]["18"] = askedAnswer.Text()
	want.Text["f.asked_shared"]["18"] = sharedAnswer.Text()
	delete(want.Text["f.gone"], "18")
	delete(want.Setups["f"][SetupKey(oldSetup)], "18")
	want.Setups["f"][SetupKey(newSetup)] = map[string]string{"18": askedAnswer.SetupText()}
	for id := range want.Text {
		if !maps.Equal(a.Text[id], want.Text[id]) {
			t.Errorf("%s: got %v, want %v", id, a.Text[id], want.Text[id])
		}
	}
	if !slices.Equal(slices.Sorted(maps.Keys(a.Text)), slices.Sorted(maps.Keys(want.Text))) {
		t.Errorf("cases: got %v, want %v", slices.Sorted(maps.Keys(a.Text)), slices.Sorted(maps.Keys(want.Text)))
	}
	for key, byTarget := range want.Setups["f"] {
		if !maps.Equal(a.Setups["f"][key], byTarget) {
			t.Errorf("setup %q: got %v, want %v", key, a.Setups["f"][key], byTarget)
		}
	}
	if len(a.Setups["f"]) != len(want.Setups["f"]) {
		t.Errorf("setups: got %d, want %d", len(a.Setups["f"]), len(want.Setups["f"]))
	}

	// A target that no longer runs a case asked for (its releases were
	// narrowed) loses the case's answer there, and the setup only it ran.
	a = base()
	if err := a.MergeSome("12", nil, regexp.MustCompile(`^f\.asked$`).MatchString); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.Text["f.asked"]["12"]; ok {
		t.Errorf("f.asked keeps its answer on 12, which no longer runs it")
	}
	if _, ok := a.Text["f.asked"]["18"]; !ok {
		t.Errorf("f.asked lost its answer on 18, which was not recorded")
	}
	if _, ok := a.Setups["f"][SetupKey(oldSetup)]["12"]; ok {
		t.Errorf("the setup only f.asked ran keeps 12")
	}
	if !maps.Equal(a.Text["f.shares"], base().Text["f.shares"]) {
		t.Errorf("f.shares changed: %v", a.Text["f.shares"])
	}

	// The same cases recorded as every case of the target: the others lose
	// their answers there, and the setups only those cases ran.
	a = base()
	if err := a.Merge("18", cases); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"f.shares", "f.gone", "g.other"} {
		if _, ok := a.Text[id]["18"]; ok {
			t.Errorf("%s keeps an answer on 18 after a recording of every case", id)
		}
	}
	if _, ok := a.Setups["f"][SetupKey(oldSetup)]["18"]; ok {
		t.Errorf("the old setup keeps 18 after a recording of every case")
	}
}

// TestNounAndHeader: a corpus that calls its targets otherwise, and opens
// its index with lines of its own, writes them; ReadAnswers reads the rest
// as it would.
func TestNounAndHeader(t *testing.T) {
	dir := t.TempDir()
	a, err := ReadAnswers(dir, []string{"17", "18"}, "a test")
	if err != nil {
		t.Fatal(err)
	}
	a.Noun, a.Header = "release", "# fixture 0123456789abcdef readout 3\n"
	ok := &Answer{Statement: "CREATE TABLE t ()", Changes: []string{"+ pg_class  table t\n"}}
	if err := a.Merge("18", []Recorded{{ID: "x.ok", Family: "f", Answer: ok}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Write(dir); err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "# fixture 0123456789abcdef readout 3\n# Each case's result on each release; equal letters in a row mean equal answers (answers/<family>.txt).\nid\t17\t18\nx.ok\t\tok A\n"; string(index) != want {
		t.Errorf("index.tsv:\n%s\nwant:\n%s", index, want)
	}
	answers, err := os.ReadFile(filepath.Join(dir, "answers", "f.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "# f: what each release did with each case. Recorded by a test; never edit by hand.\n"; !strings.HasPrefix(string(answers), want) {
		t.Errorf("answers/f.txt starts\n%s\nwant\n%s", answers, want)
	}
	b, err := ReadAnswers(dir, []string{"17", "18"}, "a test")
	if err != nil {
		t.Fatal(err)
	}
	if b.Text["x.ok"]["18"] != ok.Text() || len(b.On) != 0 {
		t.Errorf("read back %+v", b)
	}
}

// TestEmptyIntent: an empty intent states none on any target.
func TestEmptyIntent(t *testing.T) {
	in, err := ParseIntent(" ")
	if err != nil || in != nil {
		t.Fatalf("ParseIntent(\" \") = %v, %v", in, err)
	}
	if got := in.At(Target{Release: MustVersion("18")}); got != "" {
		t.Errorf("At = %q", got)
	}
}

// TestIntentOrder: a part with no scope comes last, and a part an earlier
// part covers, which would never hold, is refused.
func TestIntentOrder(t *testing.T) {
	for _, s := range []string{
		"12-14 cannot x | 15+ success",
		"12 success | cannot x",
		"8.0.16+ success | 5.7@lctn0 error 1146 | @lctn1,lctn2 error 1050 | error 1064",
		"-8.0.12 error 1064 | 8.0.28-8.0.32 crash | success",
		"5.7-8.0.28 error 1064 | 8.0 success",
		"@lctn1 error 1146 | @lctn1,lctn2 error 1050",
		"@lctn0 error 1146 | 8.0@lctn1 success",
	} {
		if _, err := ParseIntent(s); err != nil {
			t.Errorf("ParseIntent(%q): %v", s, err)
		}
	}
	for _, c := range []struct{ intent, want string }{
		{"12-14 x | y | 18+ z", `intent part "y" names no release or profile`},
		{"success | 12 cannot x", `intent part "success" names no release or profile`},
		{"12+ success | 14 cannot x", `intent part "cannot x" never holds: "success" before it`},
		{"8.0 error 1064 | 8.0.16-8.0.28 success", `intent part "success" never holds`},
		{"-8.0.28 error 1064 | 5.7 success", `intent part "success" never holds`},
		{"@lctn1,lctn2 error 1050 | 9.7@lctn2 success", `intent part "success" never holds`},
		{"8.0 error 1064 | 8.0.16@lctn0 success", `intent part "success" never holds`},
	} {
		_, err := ParseIntent(c.intent)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("ParseIntent(%q) = %v, want an error containing %q", c.intent, err, c.want)
		}
	}
}

// TestHeadLessFinalNewline: a statement, a setup statement or a message
// ending in a newline is written without it; a warning keeps it.
func TestHeadLessFinalNewline(t *testing.T) {
	if got, want := Head([]string{"CREATE TABLE t (a INT)\n"}, "ALTER TABLE t\nADD b INT\n"), "   setup: CREATE TABLE t (a INT)\n   ALTER TABLE t\n   ADD b INT\n"; got != want {
		t.Errorf("Head = %q, want %q", got, want)
	}
	a := &Answer{Statement: "DROP TABLE t", Code: "1051", Message: "Unknown table 't'\n", Notes: []string{IndentLines("warning: 1 x\n", "          ")}}
	if want := "   DROP TABLE t\nresult: ERROR 1051\nmessage: Unknown table 't'\nwarning: 1 x\n          \nchanges: none\n"; a.Text() != want {
		t.Errorf("Text = %q, want %q", a.Text(), want)
	}
}
