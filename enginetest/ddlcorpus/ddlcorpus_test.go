package ddlcorpus

import (
	"os"
	"path/filepath"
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
	if _, err := ParseRange("8.0.29-8.0.11"); err == nil {
		t.Error("a backwards range parsed")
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
