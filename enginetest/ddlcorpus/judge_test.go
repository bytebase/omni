package ddlcorpus

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/enginetest"
)

// A recorder is a testing.TB that keeps what a check reports.
type recorder struct {
	testing.TB
	errors []string
	fatal  string
}

func (r *recorder) Helper()             {}
func (r *recorder) Log(...any)          {}
func (r *recorder) Logf(string, ...any) {}
func (r *recorder) Error(args ...any)   { r.errors = append(r.errors, fmt.Sprint(args...)) }
func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}
func (r *recorder) Fatal(args ...any) { r.fatal = fmt.Sprint(args...); runtime.Goexit() }
func (r *recorder) Fatalf(format string, args ...any) {
	r.fatal = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// reported runs a check and returns what it reported.
func reported(t *testing.T, check func(testing.TB)) *recorder {
	r := &recorder{TB: t}
	done := make(chan bool)
	go func() {
		defer close(done)
		check(r)
	}()
	<-done
	return r
}

// A judgedCorpus is a corpus of two releases, whose answers and whose
// catalog's results are given by case and release.
type judgedCorpus struct {
	*Judge
	t *testing.T
}

func newJudgedCorpus(t *testing.T, compare *Comparison) *judgedCorpus {
	targets := []Target{{Release: MustVersion("1")}, {Release: MustVersion("2")}}
	return &judgedCorpus{t: t, Judge: &Judge{Dir: t.TempDir(), Answers: NewAnswers([]string{"1", "2"}, "a test"), Targets: targets,
		Engine: "Engine", Name: "engine", Agrees: func(e, o string) bool { return e == "42" && o == "syntax" }, Compare: compare}}
}

// answer sets a case's answer on both releases: a result, and rows of the
// relation names that came.
func (c *judgedCorpus) answer(id, result string, came ...string) {
	a := &Answer{Statement: id, Message: "no", Changes: cameRows(came)}
	if result != verdictOK {
		a.Code = result
	}
	c.Answers.Text[id] = map[string]string{"1": a.Text(), "2": a.Text()}
	c.Answers.Family[id] = "f"
}

func cameRows(names []string) []string {
	var out []string
	for _, n := range names {
		out = append(out, "+ names  "+n+"\n")
	}
	return out
}

// omni is what a test's catalog does with a case: a result, and the names
// that come.
type omni struct {
	result string
	came   []string
}

func (o omni) Exec(string) string { return o.result }

func (o omni) did(x *Judge) Did {
	d := Did{Result: o.result, readChanges: x.Compare != nil}
	for _, n := range o.came {
		d.changes = append(d.changes, Change{Mark: "+", Relation: "names", Name: n})
	}
	return d
}

// check checks what omni does, the same on both releases but for the cases
// of only2, and returns the first line of each problem.
func (c *judgedCorpus) check(both map[string]omni, only2 map[string]omni) []string {
	c.t.Helper()
	r := reported(c.t, func(tb testing.TB) {
		c.Check(tb, func() ([]*Judged, error) {
			var out []*Judged
			for i, tg := range c.Targets {
				j := c.Target(tg)
				for id, o := range both {
					if two, ok := only2[id]; ok && i == 1 {
						o = two
					}
					if o.result == unjudged {
						j.Unjudged(id)
						continue
					}
					j.Case(id, o.did(c.Judge))
				}
				out = append(out, j)
			}
			return out, nil
		})
	})
	if r.fatal != "" {
		return []string{"fatal: " + r.fatal}
	}
	var out []string
	for _, e := range r.errors {
		first, rest, _ := strings.Cut(e, "\n")
		first, _, _ = strings.Cut(first, ". ")
		first, _, _ = strings.Cut(first, " (")
		out = append(out, first+strings.Repeat("!", strings.Count(rest, " on ")))
	}
	return out
}

func (c *judgedCorpus) file(name string) string {
	b, err := os.ReadFile(filepath.Join(c.Dir, name))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(b)
}

func (c *judgedCorpus) want(step string, got []string, want ...string) {
	c.t.Helper()
	if diff := cmp.Diff(want, got); diff != "" {
		c.t.Errorf("%s (-want +got):\n%s", step, diff)
	}
}

func recordMode(t *testing.T, mode string) {
	t.Setenv("CI", "")
	t.Setenv(enginetest.RecordEnv, mode)
}

func updating(t *testing.T, on bool) {
	if err := flag.Set("update-compat", fmt.Sprint(on)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = flag.Set("update-compat", "false") })
}

// TestJudgeResults: how omni.tsv is written, and what each move of a result
// is: committed, or never.
func TestJudgeResults(t *testing.T) {
	c := newJudgedCorpus(t, nil)
	for id, r := range map[string]string{"agrees": "ok", "code": "7", "closes": "ok", "shifts": "7", "syntax": "42", "twin": "9"} {
		c.answer(id, r)
	}
	now := map[string]omni{"agrees": {result: "ok"}, "code": {result: "7"}, "closes": {result: "8"}, "shifts": {result: "ok"},
		"syntax": {result: "syntax"}, "twin": {result: unjudged}}
	recordMode(t, "")
	c.want("with no file", c.check(now, nil), "a case has no verdict in "+c.verdictsPath()+strings.Repeat("!", 12))

	recordMode(t, "1")
	c.want("a recording", c.check(now, map[string]omni{"closes": {result: "setup:8"}}))
	const recorded = "id\treleases\tengine\tomni\nagrees\t1-2\tok\tok\ncloses\t1\tok\t8\ncloses\t2\tok\tsetup:8\ncode\t1-2\t7\t7\n" +
		"shifts\t1-2\t7\tok\nsyntax\t1-2\t42\tsyntax\ntwin\t1-2\t9\tunjudged\n"
	if diff := cmp.Diff(recorded, c.file("omni.tsv")); diff != "" {
		t.Fatalf("omni.tsv (-want +got):\n%s", diff)
	}

	recordMode(t, "")
	moved := map[string]omni{"agrees": {result: "8"}, "code": {result: "7"}, "closes": {result: "ok"}, "shifts": {result: "8"},
		"syntax": {result: "42"}, "twin": {result: "9"}}
	c.want("moved", c.check(moved, nil),
		"a difference closed: omni now does what Engine does!!", "a known difference is now another one!!",
		"a case's result is newly judged, or no longer!!", "omni agrees with Engine in another form!!",
		"a regression: omni agreed with Engine and no longer does!!")
	updating(t, true)
	c.want("updated", c.check(moved, nil), "a regression: omni agreed with Engine and no longer does!!")
	const updated = "id\treleases\tengine\tomni\nagrees\t1-2\tok\tok\ncloses\t1-2\tok\tok\ncode\t1-2\t7\t7\n" +
		"shifts\t1-2\t7\t8\nsyntax\t1-2\t42\t42\ntwin\t1-2\t9\t9\n"
	if diff := cmp.Diff(updated, c.file("omni.tsv")); diff != "" {
		t.Errorf("omni.tsv updated (-want +got):\n%s", diff)
	}
	recordMode(t, "verify")
	c.want("updated in verify mode", c.check(moved, nil),
		"fatal: -update-compat cannot be combined with "+enginetest.RecordEnv+"=verify: verification writes nothing")
	updating(t, false)

	// A recording answers otherwise, drops a case and adds one.
	recordMode(t, "")
	c.answer("code", "8")
	c.answer("new", "ok")
	delete(moved, "shifts")
	moved["agrees"], moved["new"] = omni{result: "ok"}, omni{result: "ok"}
	c.want("another recording", c.check(moved, nil), "a case has no verdict in "+c.verdictsPath()+"!!",
		"a row names a case the corpus does not run!!", "Engine's answer is not the one the row records, so a recording changed it!!")
	recordMode(t, "1")
	c.want("judged again", c.check(moved, nil))
	if got := c.file("omni.tsv"); !strings.Contains(got, "code\t1-2\t8\t7\n") || !strings.Contains(got, "new\t1-2\tok\tok\n") || strings.Contains(got, "shifts") {
		t.Errorf("omni.tsv judged again:\n%s", got)
	}
}

// TestJudgeChanges: the same for omni_changes.tsv, whose rows are the
// differences of the cases compared.
func TestJudgeChanges(t *testing.T) {
	c := newJudgedCorpus(t, &Comparison{Relations: map[string][]string{"names": nil}, Refusals: true, Unjudged: true})
	c.answer("same", "ok", "a")
	c.answer("differs", "ok", "a", "b")
	c.answer("refused", "7", "a")
	c.answer("taken", "7")
	c.answer("left", "ok")
	for _, tg := range []string{"1", "2"} {
		c.Answers.Text["left"][tg] = strings.Replace(c.Answers.Text["left"][tg], "changes: none\n", "changes: 1 rows\n+ stats  s\n", 1)
	}
	now := map[string]omni{"same": {"ok", []string{"a"}}, "differs": {"ok", []string{"a", "c"}}, "refused": {"8", nil}, "taken": {"ok", []string{"z"}}, "left": {result: "ok"}}
	recordMode(t, "1")
	c.want("a recording", c.check(now, map[string]omni{"differs": {"ok", []string{"a"}}}))
	const recorded = "id\treleases\tside\tchange\ndiffers\t1-2\tengine\t+ names  b\ndiffers\t1\tomni\t+ names  c\nleft\t1-2\tunjudged\tstats\nrefused\t1-2\tengine\t+ names  a\n"
	if diff := cmp.Diff(recorded, c.file("omni_changes.tsv")); diff != "" {
		t.Fatalf("omni_changes.tsv (-want +got):\n%s", diff)
	}
	recordMode(t, "")
	c.want("the same again", c.check(now, map[string]omni{"differs": {"ok", []string{"a"}}}))

	moved := map[string]omni{"same": {"ok", nil}, "differs": {"ok", []string{"a", "b"}}, "refused": {"8", []string{"x"}}, "taken": {"7", []string{"z"}}, "left": {result: "9"}}
	results := []string{"a difference closed: omni now does what Engine does!!", "a regression: omni agreed with Engine and no longer does!!"}
	c.want("moved", c.check(moved, nil), append(slices.Clone(results),
		"a change difference closed: omni's statement now changes what Engine's did!!", "a known change difference is now another one!!",
		"a case is newly compared, and its changes differ!!", "a case "+c.changesPath()+" lists is no longer compared!!",
		"a regression: a statement that changed what Engine's did no longer does!!")...)
	updating(t, true)
	c.want("updated", c.check(moved, nil), results[1], "a regression: a statement that changed what Engine's did no longer does!!")
	const updated = "id\treleases\tside\tchange\nrefused\t1-2\tengine\t+ names  a\nrefused\t1-2\tomni\t+ names  x\ntaken\t1-2\tomni\t+ names  z\n"
	if diff := cmp.Diff(updated, c.file("omni_changes.tsv")); diff != "" {
		t.Errorf("omni_changes.tsv updated (-want +got):\n%s", diff)
	}
}

// fakeCatalog is omni's in TestJudgeFixture: "add x", refused when x is
// there, and "no", refused after it added y.
type fakeCatalog struct{ names map[string]bool }

func (c fakeCatalog) Exec(sql string) string {
	name, ok := strings.CutPrefix(sql, "add ")
	switch {
	case !ok:
		c.names["y"] = true
		return "7"
	case c.names[name]:
		return "5"
	}
	c.names[name] = true
	return "ok"
}

func (c fakeCatalog) Read() *Snapshot {
	s := NewSnapshot()
	for n := range c.names {
		_ = s.Add("names", n, &Row{Name: n})
	}
	return s
}

// TestJudgeFixture: the fixture's differences and each setup's are listed
// once, under them, and a case's changes start from what its setup left.
func TestJudgeFixture(t *testing.T) {
	c := newJudgedCorpus(t, &Comparison{Relations: map[string][]string{"names": nil}, Refusals: true, Fixture: true})
	c.Targets = c.Targets[:1]
	if err := WriteTargetFile(c.Dir, "baseline", "1", "# header\n", "names  a\nnames  b\n"); err != nil {
		t.Fatal(err)
	}
	c.Answers.Setups["f"] = map[string]map[string]string{}
	answer := func(id string, a *Answer) {
		c.Answers.Family[id], c.Answers.Text[id] = "f", map[string]string{"1": a.Text()}
		if len(a.Setup) > 0 {
			c.Answers.Setups["f"][SetupKeyOf(a.Text())] = map[string]string{"1": a.SetupText()}
		}
	}
	setup := []string{"add s", "add\tt"}
	answer("one", &Answer{Setup: setup, SetupChanges: cameRows([]string{"s"}), Statement: "add n", Changes: cameRows([]string{"n"})})
	answer("two", &Answer{Setup: setup, SetupChanges: cameRows([]string{"s"}), Statement: "no", Code: "7"})
	answer("three", &Answer{Setup: []string{"add a"}, Statement: "add n"})
	check := func() []string {
		r := &recorder{TB: t}
		c.Check(r, func() ([]*Judged, error) {
			fixture := fakeCatalog{map[string]bool{"a": true}}
			j := c.Target(c.Targets[0])
			j.Fixture(fixture.Read())
			for id, run := range map[string][]string{"one": {"add s", "add t", "add n"}, "two": {"add s", "add t", "no"}, "three": {"add a", "add n"}} {
				if !j.Reads(id) {
					t.Errorf("%s is not read", id)
				}
				j.Case(id, c.Run(fakeCatalog{map[string]bool{"a": true}}, run[:len(run)-1], run[len(run)-1], fixture.Read()))
			}
			return []*Judged{j}, nil
		})
		return r.errors
	}
	recordMode(t, "1")
	if got := check(); got != nil {
		t.Errorf("a recording: %q", got)
	}
	if diff := cmp.Diff("id\treleases\tengine\tomni\none\t1\tok\tok\nthree\t1\tok\tsetup:5\ntwo\t1\t7\t7\n", c.file("omni.tsv")); diff != "" {
		t.Errorf("omni.tsv (-want +got):\n%s", diff)
	}
	const want = "id\treleases\tside\tchange\n(baseline)\t1\tengine\t+ names  b\n(setup) add s; add\\tt\t1\tomni\t+ names  t\ntwo\t1\tomni\t+ names  y\n"
	if diff := cmp.Diff(want, c.file("omni_changes.tsv")); diff != "" {
		t.Errorf("omni_changes.tsv (-want +got):\n%s", diff)
	}
	recordMode(t, "")
	if got := check(); got != nil {
		t.Errorf("the same again: %q", got)
	}
}

// TestTargetRuns: a cell names the targets it was folded from, by release
// and profile, and a target the corpus lacks is an error.
func TestTargetRuns(t *testing.T) {
	var targets []Target
	for _, s := range []string{"5.7/l0", "5.7/l1", "8.0/l0", "8.4/l0", "8.4/l1", "9.7/l0", "9.7/l1"} {
		tg, err := ParseTarget(s)
		if err != nil {
			t.Fatal(err)
		}
		targets = append(targets, tg)
	}
	runs := newTargetRuns(targets)
	values := map[string]string{"5.7/l0": "a", "5.7/l1": "a", "8.0/l0": "a", "8.4/l0": "a", "8.4/l1": "a", "9.7/l1": "b"}
	var got []string
	back := map[string]string{}
	for _, r := range foldTargets(runs, func(t string) (string, bool) { v, ok := values[t]; return v, ok }) {
		got = append(got, r.targets+" "+r.value)
		ts, err := runs.parse(r.targets)
		if err != nil {
			t.Fatal(err)
		}
		for _, tg := range ts {
			back[tg] = r.value
		}
	}
	if want := []string{"5.7-8.4/l0,l1 a", "9.7/l1 b"}; !slices.Equal(got, want) {
		t.Errorf("folded as %q, want %q", got, want)
	}
	if diff := cmp.Diff(values, back); diff != "" {
		t.Errorf("read back (-want +got):\n%s", diff)
	}
	for _, bad := range []string{"5.7", "5.6/l0", "8.4-5.7/l0", "8.0/l1", "5.7/l0,l2", ""} {
		if ts, err := runs.parse(bad); err == nil {
			t.Errorf("%q reads as %q", bad, ts)
		}
	}
}
