package ddlcorpus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
)

// A Judge holds an engine's catalog in omni to the answers of a corpus, in
// two tables of the corpus directory:
//
//   - omni.tsv: what the engine did with each case and what omni does, with
//     the targets they hold on;
//   - omni_changes.tsv, for a corpus with a Comparison: where the rows
//     omni's statement changes differ from the ones the engine's changed.
//
// A row of either passes when omni still does what it records: an agreement,
// or a known difference. A case that agreed and no longer does is a
// regression, and is never written. A difference that closed, or is now
// another, is committed with -update-compat. What a recording of the corpus
// changed in omni.tsv, a new case, one the corpus no longer runs or another
// answer, is written with OMNI_RECORD=1.
type Judge struct {
	Dir     string
	Answers *Answers
	Targets []Target // the corpus's, in the index's order
	Engine  string   // the engine as messages name it
	Name    string   // the engine as omni.tsv's column names it
	Side    string   // the engine as omni_changes.tsv names its side; "" for Name
	// Agrees reports whether two results that differ in form are one, as a
	// syntax error omni gives no code is the engine's syntax error; nil for
	// none.
	Agrees func(engine, omni string) bool
	// Compare says what of a case's changes is compared; nil holds omni to
	// the results alone, and keeps no omni_changes.tsv.
	Compare *Comparison
}

// A Catalog is omni's, holding a target's fixture, for one case to run on.
type Catalog interface {
	// Exec runs sql and says what omni did: "ok", the code of the first
	// statement it refuses or another word for a refusal with none, "skip"
	// when it runs none of them, or "panic".
	Exec(sql string) string
	// Read is the catalog's state, written with the relations, names and
	// columns of the engine's readout.
	Read() *Snapshot
}

// What omni's result may be beside a refusal.
const (
	verdictOK    = "ok"
	verdictSkip  = "skip"
	verdictPanic = "panic"
	setupPrefix  = "setup:" // before the result of a setup omni refuses

	// unjudged is the result of a case the engine's test does not judge
	// (Judged.Unjudged), which counts neither for nor against omni; and the
	// side of omni_changes.tsv's row for one whose changed rows are all left
	// out (Comparison.Unjudged), with their relations.
	unjudged = "unjudged"
)

// refuses reports whether a result is a refusal of the statement.
func refuses(result string) bool {
	switch result {
	case verdictOK, verdictSkip, verdictPanic, unjudged, Crash:
		return false
	}
	return !strings.HasPrefix(result, setupPrefix)
}

// Did is what omni did with a case: its result and, when the catalog was
// read, what its setup and its statement changed.
type Did struct {
	Result         string
	setup, changes []Change
	readSetup      bool
	readChanges    bool
}

// Run runs a case on cat as the recording ran it on the engine: its setup,
// then its statement. fixture is what cat holds before it; with nil, the
// catalog is not read and the result is all there is.
func (x *Judge) Run(cat Catalog, setup []string, statement string, fixture *Snapshot) Did {
	for _, s := range setup {
		if v := cat.Exec(s); v != verdictOK && v != verdictSkip {
			return Did{Result: setupPrefix + v}
		}
	}
	var d Did
	before := fixture
	if fixture != nil && len(setup) > 0 {
		before = cat.Read()
		if x.Compare.Fixture {
			d.setup, d.readSetup = ChangesBetween(fixture, before), true
		}
	}
	d.Result = cat.Exec(statement)
	if fixture != nil && (d.Result == verdictOK || x.Compare.Refusals && refuses(d.Result)) {
		d.changes, d.readChanges = ChangesBetween(before, cat.Read()), true
	}
	return d
}

// A verdict is what the engine did with a case and what omni does.
type verdict struct{ engine, omni string }

func (x *Judge) agrees(v verdict) bool {
	return v.engine == v.omni || x.Agrees != nil && x.Agrees(v.engine, v.omni)
}

func (x *Judge) side() string {
	if x.Side == "" {
		return x.Name
	}
	return x.Side
}

// A Judged is what one target's cases did, on the engine and in omni. One
// goroutine fills it.
type Judged struct {
	judge    *Judge
	target   Target
	name     string
	verdicts map[string]verdict  // by case, and by statement of the fixture omni refuses
	changes  map[string][]string // the differences of each case compared, and of the fixture and each setup
	setupOf  map[string]string   // a setup compared -> a case that runs it
}

// Target starts what one target's cases did.
func (x *Judge) Target(t Target) *Judged {
	return &Judged{judge: x, target: t, name: t.String(), verdicts: map[string]verdict{}, changes: map[string][]string{}, setupOf: map[string]string{}}
}

// Refused adds a statement of the fixture, "<file>:<line>", which the engine
// takes and omni refuses with result.
func (j *Judged) Refused(statement, result string) {
	j.verdicts["fixture/"+statement] = verdict{verdictOK, result}
}

// Fixture compares the fixture as omni's catalog holds it with the target's
// baseline, where the corpus's Comparison asks for it.
func (j *Judged) Fixture(s *Snapshot) {
	if c := j.judge.Compare; c != nil && c.Fixture {
		engine := ReadBaseline(ReadTargetFile(j.judge.Dir, "baseline", j.name))
		j.changes[baselineName] = c.differences(j.target, j.judge.side(), engine, ChangesBetween(NewSnapshot(), s))
	}
}

// baselineName names the fixture in the tables that list it once.
const baselineName = "(baseline)"

// Reads reports whether a case's changes on the target are compared if omni
// answers as the engine did, or its setup's are: whether to give Run a
// fixture.
func (j *Judged) Reads(id string) bool {
	c := j.judge.Compare
	if c == nil {
		return false
	}
	text, ok := j.judge.Answers.Answer(id, j.name)
	if !ok {
		return false
	}
	r := ResultOf(text)
	return c.compares(verdict{r, r}) || c.Fixture && SetupKeyOf(text) != ""
}

// Case adds what omni did with a case, beside the target's answer. A case
// the target has no answer to is left out: CheckCases fails it.
func (j *Judged) Case(id string, d Did) {
	x := j.judge
	text, ok := x.Answers.Answer(id, j.name)
	if !ok {
		return
	}
	v := verdict{ResultOf(text), d.Result}
	j.verdicts[id] = v
	if d.readChanges && x.Compare.compares(v) {
		j.changes[id] = x.Compare.differences(j.target, x.side(), ReadChanges(text), d.changes)
	}
	if !d.readSetup {
		return
	}
	name := oneLine.Replace(setupName(SetupKeyOf(text)))
	if _, done := j.changes[name]; done {
		return
	}
	if engine, ok := x.Answers.setup(id, j.name); ok {
		j.changes[name] = x.Compare.differences(j.target, x.side(), ReadChanges(engine), d.setup)
		j.setupOf[name] = id
	}
}

// Unjudged adds a case whose result says nothing of omni, as where the engine
// answers for a transaction that omni's catalog does not model.
func (j *Judged) Unjudged(id string) { j.Case(id, Did{Result: unjudged}) }

// Check judges the corpus with judge, which returns what each target's cases
// did, and holds that to the two tables.
func (x *Judge) Check(t testing.TB, judge func() ([]*Judged, error)) {
	t.Helper()
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatal(err)
	}
	if mode == enginetest.ModeVerify && compat.Updating() {
		t.Fatalf("-update-compat cannot be combined with %s=verify: verification writes nothing", enginetest.RecordEnv)
	}
	now, err := judge()
	if err != nil {
		t.Fatal(err)
	}
	old, err := x.readVerdicts()
	if err != nil {
		t.Fatal(err)
	}
	x.checkVerdicts(t, mode, old, now)
	if x.Compare != nil {
		x.checkChanges(t, mode, old, now)
	}
}

func (x *Judge) checkVerdicts(t testing.TB, mode enginetest.Mode, old map[string]map[string]verdict, now []*Judged) {
	t.Helper()
	recording := mode == enginetest.ModeRecord
	next := map[string]map[string]verdict{}
	var fresh, gone, moved, marked, closed, shifted, restated, regressed []string
	changed := false
	keep := func(id, tg string, v verdict) {
		if next[id] == nil {
			next[id] = map[string]verdict{}
		}
		next[id][tg] = v
	}
	for _, j := range now {
		tg := j.name
		for id, got := range j.verdicts {
			was, ok := old[id][tg]
			row := func() string {
				return fmt.Sprintf("%s on %s: %s %s, omni now %s, the row records %s", id, tg, x.Engine, got.engine, got.omni, was.omni)
			}
			switch {
			case !ok:
				fresh = append(fresh, fmt.Sprintf("%s on %s: %s %s, omni %s", id, tg, x.Engine, got.engine, got.omni))
				if recording {
					keep(id, tg, got)
					changed = true
				}
				continue
			case got.engine != was.engine:
				moved = append(moved, fmt.Sprintf("%s on %s: %s now %s, the row records %s", id, tg, x.Engine, got.engine, was.engine))
				if recording {
					keep(id, tg, got)
					changed = true
					continue
				}
			case got.omni == was.omni:
			case x.agrees(was) && !x.agrees(got) && got.omni != unjudged:
				regressed = append(regressed, fmt.Sprintf("%s on %s: %s %s, omni now %s", id, tg, x.Engine, got.engine, got.omni))
			case compat.Updating():
				keep(id, tg, got)
				changed = true
				continue
			case was.omni == unjudged || got.omni == unjudged:
				marked = append(marked, row())
			case x.agrees(was):
				restated = append(restated, row())
			case x.agrees(got):
				closed = append(closed, row())
			default:
				shifted = append(shifted, row())
			}
			keep(id, tg, was)
		}
		for id, byTarget := range old {
			if v, ok := byTarget[tg]; ok {
				if _, ok := j.verdicts[id]; !ok {
					gone = append(gone, fmt.Sprintf("%s on %s", id, tg))
					if recording {
						changed = true
					} else {
						keep(id, tg, v)
					}
				}
			}
		}
	}

	path := x.verdictsPath()
	run := enginetest.RunCommand(t)
	record := enginetest.RecordEnv + "=1 " + run
	if !recording {
		reportLines(t, "a case has no verdict in "+path+". Judge it:\n  "+record, fresh)
		reportLines(t, "a row names a case the corpus does not run. Judge again:\n  "+record, gone)
		reportLines(t, x.Engine+"'s answer is not the one the row records, so a recording changed it. Judge again:\n  "+record, moved)
	}
	reportLines(t, "a difference closed: omni now does what "+x.Engine+" does. Commit it:\n  "+run+" -update-compat", closed)
	reportLines(t, "a known difference is now another one. Commit it:\n  "+run+" -update-compat", shifted)
	reportLines(t, "a case's result is newly judged, or no longer. Commit it:\n  "+run+" -update-compat", marked)
	reportLines(t, "omni agrees with "+x.Engine+" in another form. Commit it:\n  "+run+" -update-compat", restated)
	reportLines(t, "a regression: omni agreed with "+x.Engine+" and no longer does", regressed)
	t.Log("\n" + x.verdictTally(now))

	if changed && mode != enginetest.ModeVerify {
		if err := x.writeVerdicts(next); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
	}
}

// checkChanges holds what each statement changes to omni_changes.tsv, as
// checkVerdicts holds results to omni.tsv, of which old are the rows. A case
// whose differences closed or became others, one newly compared, and one no
// longer compared (omni.tsv says why) are committed with -update-compat; a
// recording writes the file again.
func (x *Judge) checkChanges(t testing.TB, mode enginetest.Mode, oldVerdicts map[string]map[string]verdict, now []*Judged) {
	t.Helper()
	path := x.changesPath()
	old, err := x.readChanges()
	if err != nil {
		t.Fatal(err)
	}
	// With no file yet, every case is judged anew, as a recording judges it.
	_, statErr := os.Stat(path)
	recording := mode == enginetest.ModeRecord || errors.Is(statErr, os.ErrNotExist)
	next := map[string]map[string][]string{}
	var closed, shifted, judged, gone, regressed []string
	changed := false
	for _, j := range now {
		tg := j.name
		wasJudged := j.comparedIn(oldVerdicts)
		for id, got := range j.changes {
			if next[id] == nil {
				next[id] = map[string][]string{}
			}
			was := old[id][tg]
			if !wasJudged(id) {
				if len(got) > 0 {
					judged = append(judged, fmt.Sprintf("%s on %s: %d differences", id, tg, len(got)))
				}
				next[id][tg] = got
				changed = changed || len(got) > 0
				continue
			}
			var fresh []string
			for _, d := range got {
				if !slices.Contains(was, d) {
					fresh = append(fresh, d)
				}
			}
			switch {
			case len(fresh) == 0 && len(got) == len(was):
				next[id][tg] = was
			case len(was) == 0 && !recording && !strings.HasPrefix(fresh[0], unjudged+" "):
				for _, d := range fresh {
					regressed = append(regressed, fmt.Sprintf("%s on %s: %s", id, tg, d))
				}
				next[id][tg] = was
			case len(fresh) == 0:
				closed = append(closed, fmt.Sprintf("%s on %s: %d of %d differences closed", id, tg, len(was)-len(got), len(was)))
				next[id][tg] = got
				changed = true
			default:
				shifted = append(shifted, fmt.Sprintf("%s on %s: %d differences closed, %d others, such as %s", id, tg, len(was)-(len(got)-len(fresh)), len(fresh), fresh[0]))
				next[id][tg] = got
				changed = true
			}
		}
		for id, byTarget := range old {
			if _, ok := byTarget[tg]; ok {
				if _, judgedNow := j.changes[id]; !judgedNow {
					gone = append(gone, fmt.Sprintf("%s on %s", id, tg))
					changed = true
				}
			}
		}
	}
	run := enginetest.RunCommand(t)
	updating := compat.Updating() || recording
	if !updating {
		reportLines(t, "a change difference closed: omni's statement now changes what "+x.Engine+"'s did. Commit it:\n  "+run+" -update-compat", closed)
		reportLines(t, "a known change difference is now another one. Commit it:\n  "+run+" -update-compat", shifted)
		reportLines(t, "a case is newly compared, and its changes differ. Commit them:\n  "+run+" -update-compat", judged)
		reportLines(t, "a case "+path+" lists is no longer compared (see omni.tsv). Commit it:\n  "+run+" -update-compat", gone)
	}
	reportLines(t, "a regression: a statement that changed what "+x.Engine+"'s did no longer does", regressed)
	t.Log("\n" + x.changeTally(now))
	if changed && updating && mode != enginetest.ModeVerify {
		if err := x.writeChanges(next); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
	}
}

// comparedIn reports whether the changes of a case, of a setup or of the
// fixture were compared on the target when omni.tsv held old, so that no
// row of omni_changes.tsv means they were the same.
func (j *Judged) comparedIn(old map[string]map[string]verdict) func(name string) bool {
	judged := false // whether any case was, on the target
	for _, byTarget := range old {
		if _, judged = byTarget[j.name]; judged {
			break
		}
	}
	return func(name string) bool {
		if name == baselineName {
			return judged
		}
		if id, ok := j.setupOf[name]; ok {
			v, ok := old[id][j.name]
			return ok && !strings.HasPrefix(v.omni, setupPrefix)
		}
		v, ok := old[name][j.name]
		return ok && j.judge.Compare.compares(v)
	}
}

// omniSide is omni's side of omni_changes.tsv.
const omniSide = "omni"

func (x *Judge) verdictsPath() string { return filepath.Join(x.Dir, "omni.tsv") }
func (x *Judge) changesPath() string  { return filepath.Join(x.Dir, "omni_changes.tsv") }

// targetsColumn is what a table calls its targets: releases, where each is
// one alone.
func (x *Judge) targetsColumn() string {
	if slices.ContainsFunc(x.Targets, func(t Target) bool { return t.Profile != "" }) {
		return "targets"
	}
	return "releases"
}

func (x *Judge) verdictsHeader() string {
	return "id\t" + x.targetsColumn() + "\t" + x.Name + "\tomni"
}

func (x *Judge) changesHeader() string { return "id\t" + x.targetsColumn() + "\tside\tchange" }

// readVerdicts reads omni.tsv: case id -> target -> verdict. A file that
// does not exist reads as empty.
func (x *Judge) readVerdicts() (map[string]map[string]verdict, error) {
	out := map[string]map[string]verdict{}
	return out, x.readTable(x.verdictsPath(), x.verdictsHeader(), func(id, target, engine, omni string) error {
		if out[id] == nil {
			out[id] = map[string]verdict{}
		}
		if _, dup := out[id][target]; dup {
			return fmt.Errorf("%s on %s is in two rows", id, target)
		}
		out[id][target] = verdict{engine, omni}
		return nil
	})
}

// writeVerdicts writes omni.tsv: a row for each run of targets on which a
// case's verdicts are the same, in the order of the ids and the targets.
func (x *Judge) writeVerdicts(vs map[string]map[string]verdict) error {
	runs := newTargetRuns(x.Targets)
	var b strings.Builder
	b.WriteString(x.verdictsHeader() + "\n")
	for _, id := range sortedKeys(vs) {
		for _, r := range foldTargets(runs, func(t string) (verdict, bool) { v, ok := vs[id][t]; return v, ok }) {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", id, r.targets, r.value.engine, r.value.omni)
		}
	}
	return os.WriteFile(x.verdictsPath(), []byte(b.String()), 0o644)
}

// readChanges reads omni_changes.tsv: case id -> target -> its differences,
// each its side and the change. A file that does not exist reads as empty.
func (x *Judge) readChanges() (map[string]map[string][]string, error) {
	out := map[string]map[string][]string{}
	err := x.readTable(x.changesPath(), x.changesHeader(), func(id, target, side, change string) error {
		if side != x.side() && side != omniSide && !(x.Compare.Unjudged && side == unjudged) {
			return fmt.Errorf("side %q", side)
		}
		if out[id] == nil {
			out[id] = map[string][]string{}
		}
		out[id][target] = append(out[id][target], side+" "+change)
		return nil
	})
	for _, byTarget := range out {
		for _, ds := range byTarget {
			slices.Sort(ds)
		}
	}
	return out, err
}

// writeChanges writes omni_changes.tsv: a row for each difference of a case
// on each run of targets that has it, by id and difference.
func (x *Judge) writeChanges(cs map[string]map[string][]string) error {
	runs := newTargetRuns(x.Targets)
	var b strings.Builder
	b.WriteString(x.changesHeader() + "\n")
	for _, id := range sortedKeys(cs) {
		on := map[string]map[string]bool{} // difference -> targets
		for t, ds := range cs[id] {
			for _, d := range ds {
				if on[d] == nil {
					on[d] = map[string]bool{}
				}
				on[d][t] = true
			}
		}
		for _, d := range sortedKeys(on) {
			side, change, _ := strings.Cut(d, " ")
			for _, r := range foldTargets(runs, func(t string) (bool, bool) { return true, on[d][t] }) {
				fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", id, r.targets, side, change)
			}
		}
	}
	return os.WriteFile(x.changesPath(), []byte(b.String()), 0o644)
}

// readTable reads a table of four columns, of which the second names
// targets, and calls row for each target of each row.
func (x *Judge) readTable(path, header string, row func(id, target, c, d string) error) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	runs := newTargetRuns(x.Targets)
	for n, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if n == 0 {
			if line != header {
				return fmt.Errorf("%s:1: header %q, want %q", path, line, header)
			}
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return fmt.Errorf("%s:%d: %d columns, want 4", path, n+1, len(cols))
		}
		targets, err := runs.parse(cols[1])
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, n+1, err)
		}
		for _, t := range targets {
			if err := row(cols[0], t, cols[2], cols[3]); err != nil {
				return fmt.Errorf("%s:%d: %w", path, n+1, err)
			}
		}
	}
	return nil
}

// targetRuns are the releases each profile of a corpus's targets has, which
// a table folds a row's targets by: "8.0.46/lctn1", or
// "5.7.16-9.7.4/lctn0,lctn1" for every target of each profile from one
// release to another, and "12-18" where the targets have no profile.
type targetRuns struct {
	profiles []string // in the targets' order
	releases map[string][]string
}

func newTargetRuns(targets []Target) targetRuns {
	r := targetRuns{releases: map[string][]string{}}
	for _, t := range targets {
		if r.releases[t.Profile] == nil {
			r.profiles = append(r.profiles, t.Profile)
		}
		r.releases[t.Profile] = append(r.releases[t.Profile], t.Release.String())
	}
	return r
}

// targetName is a target's name, as Target.String writes it.
func targetName(release, profile string) string {
	if profile == "" {
		return release
	}
	return release + "/" + profile
}

// parse reads the targets of a cell.
func (r targetRuns) parse(cell string) ([]string, error) {
	releases, profiles, _ := strings.Cut(cell, "/")
	from, to, ok := strings.Cut(releases, "-")
	if !ok {
		to = from
	}
	var out []string
	for _, p := range strings.Split(profiles, ",") {
		list := r.releases[p]
		i, j := slices.Index(list, from), slices.Index(list, to)
		if i < 0 || j < i {
			return nil, fmt.Errorf("targets %q", cell)
		}
		for _, rel := range list[i : j+1] {
			out = append(out, targetName(rel, p))
		}
	}
	return out, nil
}

// A targetRun is a value and the targets it holds on, as a cell names them.
type targetRun[V any] struct {
	targets string
	value   V
}

// foldTargets folds a value of each target into a run for each stretch of a
// profile's neighboring releases that share it. Profiles whose stretches span
// the same releases with the same value share a run.
func foldTargets[V comparable](r targetRuns, of func(target string) (V, bool)) []targetRun[V] {
	type stretch struct {
		releases string
		value    V
	}
	var order []stretch
	profiles := map[stretch][]string{}
	for _, p := range r.profiles {
		list := r.releases[p]
		for i := 0; i < len(list); {
			v, ok := of(targetName(list[i], p))
			if !ok {
				i++
				continue
			}
			j := i
			for j+1 < len(list) {
				if w, ok := of(targetName(list[j+1], p)); !ok || w != v {
					break
				}
				j++
			}
			s := stretch{list[i], v}
			if j > i {
				s.releases += "-" + list[j]
			}
			if profiles[s] == nil {
				order = append(order, s)
			}
			profiles[s] = append(profiles[s], p)
			i = j + 1
		}
	}
	out := make([]targetRun[V], len(order))
	for i, s := range order {
		out[i] = targetRun[V]{targetName(s.releases, strings.Join(profiles[s], ",")), s.value}
	}
	return out
}

// reportLines fails the test with one problem and the lines it holds, the
// first of them in order.
func reportLines(t testing.TB, problem string, lines []string) {
	t.Helper()
	if len(lines) == 0 {
		return
	}
	slices.Sort(lines)
	const shown = 25
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%d):\n", problem, len(lines))
	for i, l := range lines {
		if i == shown {
			fmt.Fprintf(&b, "  ... and %d more\n", len(lines)-shown)
			break
		}
		b.WriteString("  " + l + "\n")
	}
	t.Error(b.String())
}

// verdictTally says how far omni's results agree with each target's.
func (x *Judge) verdictTally(now []*Judged) string {
	rows := [][]string{{strings.TrimSuffix(x.targetsColumn(), "s"), "judged", "agree", "takes what " + x.Engine + " refuses", "refuses what " + x.Engine + " takes", "another error", "runs nothing", "refuses the setup", "not judged"}}
	for _, j := range now {
		var agree, takes, refused, other, skips, setup, skipped int
		for _, v := range j.verdicts {
			switch {
			case v.omni == unjudged:
				skipped++
			case x.agrees(v):
				agree++
			case strings.HasPrefix(v.omni, setupPrefix):
				setup++
			case v.omni == verdictSkip:
				skips++
			case v.omni == verdictOK:
				takes++
			case v.engine == verdictOK:
				refused++
			default:
				other++
			}
		}
		judged := len(j.verdicts) - skipped
		rows = append(rows, cells(j.name, judged, percent(agree, judged), takes, refused, other, skips, setup, skipped))
	}
	return alignRight(rows)
}

// changeTally says, for each target, how many cases were compared and how
// many of them changed the same rows.
func (x *Judge) changeTally(now []*Judged) string {
	rows := [][]string{{strings.TrimSuffix(x.targetsColumn(), "s"), "judged", "same changes", "only " + x.Engine + "'s", "only omni's", "not judged"}}
	for _, j := range now {
		var judged, same, engine, omni, skipped int
		for name, ds := range j.changes {
			if len(ds) == 1 && strings.HasPrefix(ds[0], unjudged+" ") {
				skipped++
				continue
			}
			if _, isCase := j.verdicts[name]; isCase {
				judged++
				if len(ds) == 0 {
					same++
				}
			}
			for _, d := range ds {
				if strings.HasPrefix(d, omniSide+" ") {
					omni++
				} else {
					engine++
				}
			}
		}
		rows = append(rows, cells(j.name, judged, percent(same, judged), engine, omni, skipped))
	}
	return alignRight(rows)
}

func percent(n, of int) string { return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(max(of, 1))) }

func cells(vs ...any) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = fmt.Sprint(v)
	}
	return out
}

// alignRight writes rows of cells in columns.
func alignRight(rows [][]string) string {
	width := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			width[i] = max(width[i], len(c))
		}
	}
	var b strings.Builder
	for _, r := range rows {
		for i, c := range r {
			if i > 0 {
				b.WriteString("  ")
			}
			fmt.Fprintf(&b, "%*s", width[i], c)
		}
		b.WriteString("\n")
	}
	return b.String()
}
