package catalog

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/ddlcorpus"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// execVerdicts is where TestDDLCorpusExec keeps, for each case of the DDL
// corpus on each target, what MySQL did with it and what omni's Exec does.
var execVerdicts = filepath.Join(ddlCorpus, "omni.tsv")

// TestDDLCorpusExec holds catalog.Exec, on each target of the DDL corpus, to
// what that target did with each case: whether it took the statement, and
// the error number it refused it with. Each case loads the fixture its
// release builds into a new catalog of the version that release is judged
// at and the profile's lower_case_table_names (execConfigOf), and runs the
// case's setup and statement on it, as the recording ran them on a fixture
// built again for the case.
//
// omni.tsv records both verdicts of every case, with the targets they hold
// on. omni's is "ok", an error number (1064 for a statement omni's parser
// refuses, as TestSimulation reads it), "error" for a refusal with no
// number, "skip" for one Exec does not run, "panic", or "setup:" and one of
// those for a setup omni refuses, which leaves the case unjudged. A
// statement of the fixture that omni refuses is a row too, named for its
// file and line.
//
// A row passes when omni still does what it records: an agreement, or a
// known difference. A row that agreed and no longer does is a regression,
// and is never written. Any other move of omni's verdict is committed with
// -update-compat: a difference that closed, or one that is now another. A
// new case, a case a recording no longer runs, and an answer a recording
// changed are written with OMNI_RECORD=1, after the corpus's own recording.
func TestDDLCorpusExec(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatal(err)
	}
	if mode == enginetest.ModeVerify && compat.Updating() {
		t.Fatalf("-update-compat cannot be combined with %s=verify: verification writes nothing", enginetest.RecordEnv)
	}
	recording := mode == enginetest.ModeRecord

	now, err := judgeCorpus(c, answers)
	if err != nil {
		t.Fatal(err)
	}
	old, err := readExecVerdicts(execVerdicts)
	if err != nil {
		t.Fatal(err)
	}
	next := map[string]map[string]execVerdict{}
	var unjudged, gone, moved, closed, shifted, regressed []string
	changed := false
	keep := func(id, tg string, v execVerdict) {
		if next[id] == nil {
			next[id] = map[string]execVerdict{}
		}
		next[id][tg] = v
	}
	for _, target := range ddlcorpus.Targets {
		tg := target.String()
		for id, got := range now[tg] {
			was, ok := old[id][tg]
			switch {
			case !ok:
				unjudged = append(unjudged, fmt.Sprintf("%s on %s: MySQL %s, omni %s", id, tg, got.engine, got.omni))
				if recording {
					keep(id, tg, got)
					changed = true
				}
				continue
			case got.engine != was.engine:
				moved = append(moved, fmt.Sprintf("%s on %s: MySQL now %s, the row records %s", id, tg, got.engine, was.engine))
				if recording {
					keep(id, tg, got)
					changed = true
					continue
				}
			case got.omni == was.omni:
			case was.agrees():
				regressed = append(regressed, fmt.Sprintf("%s on %s: MySQL %s, omni now %s", id, tg, got.engine, got.omni))
			case compat.Updating():
				keep(id, tg, got)
				changed = true
				continue
			case got.agrees():
				closed = append(closed, fmt.Sprintf("%s on %s: MySQL %s, omni now %s, the row records %s", id, tg, got.engine, got.omni, was.omni))
			default:
				shifted = append(shifted, fmt.Sprintf("%s on %s: MySQL %s, omni now %s, the row records %s", id, tg, got.engine, got.omni, was.omni))
			}
			keep(id, tg, was)
		}
		for id, byTarget := range old {
			if v, ok := byTarget[tg]; ok {
				if _, ok := now[tg][id]; !ok {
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

	run := enginetest.RunCommand(t)
	record := enginetest.RecordEnv + "=1 " + run
	if !recording {
		reportExec(t, "a case has no verdict in "+execVerdicts+". Judge it:\n  "+record, unjudged)
		reportExec(t, "a row names a case the corpus does not run. Judge again:\n  "+record, gone)
		reportExec(t, "MySQL's answer is not the one the row records, so a recording changed it. Judge again:\n  "+record, moved)
	}
	reportExec(t, "a difference closed: omni now does what MySQL does. Commit it:\n  "+run+" -update-compat", closed)
	reportExec(t, "a known difference is now another one. Commit it:\n  "+run+" -update-compat", shifted)
	reportExec(t, "a regression: omni agreed with MySQL and no longer does", regressed)
	logExecTally(t, now)

	if changed && mode != enginetest.ModeVerify {
		if err := writeExecVerdicts(execVerdicts, next); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", execVerdicts)
	}
}

// An execVerdict is what MySQL did with a case and what omni does.
type execVerdict struct{ engine, omni string }

func (v execVerdict) agrees() bool { return v.engine == v.omni }

// An execConfig is the catalog a target's cases run on: the version it is
// judged at, its profile's lower_case_table_names and the fixture its
// release builds.
type execConfig struct {
	version             Version
	lowerCaseTableNames int
	fixture             string // the fixture's hash
}

// execConfigOf is the catalog a target's cases run on. The catalog has no
// version older than 8.0, which judges 5.7, nor newer than 8.4, which judges
// 9.7.
func execConfigOf(c *enginecorpus.Corpus, tg enginecorpus.Target) (execConfig, error) {
	v := MySQL80
	if tg.Release.Compare(enginecorpus.MustVersion("8.4")) >= 0 {
		v = MySQL84
	}
	lctn, err := ddlcorpus.LowerCaseTableNames(tg.Profile)
	return execConfig{version: v, lowerCaseTableNames: lctn, fixture: c.FixtureHash(tg.Release)}, err
}

// An execRun is one case as omni runs it: a statement after a setup, on a
// catalog. Targets that run a case alike share its verdict.
type execRun struct {
	config    execConfig
	setup     string // the setup statements, joined by NUL
	statement string
}

// judgeCorpus returns, for each target, the verdicts of each case it
// answers and of each statement of the fixture omni refuses.
func judgeCorpus(c *enginecorpus.Corpus, answers *enginecorpus.Answers) (map[string]map[string]execVerdict, error) {
	fixtures := map[string][]enginecorpus.FixtureFile{}
	runOf := map[string]map[string]execRun{}
	var runs []execRun
	seen := map[execRun]bool{}
	for _, tg := range ddlcorpus.Targets {
		cases, err := c.TargetCases(tg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tg, err)
		}
		cfg, err := execConfigOf(c, tg)
		if err != nil {
			return nil, err
		}
		fixtures[cfg.fixture] = enginecorpus.FixtureFor(c.Fixture, tg.Release)
		byID := map[string]execRun{}
		for _, g := range cases {
			if _, ok := answers.Text[g.ID][tg.String()]; !ok {
				// TestDDLCorpus fails a case the answers do not answer.
				continue
			}
			r := execRun{config: cfg, setup: strings.Join(g.Setup, "\x00"), statement: g.Statement}
			byID[g.ID] = r
			if !seen[r] {
				seen[r] = true
				runs = append(runs, r)
			}
		}
		runOf[tg.String()] = byID
	}

	verdicts := make([]string, len(runs))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				verdicts[i] = judgeRun(fixtures[runs[i].config.fixture], runs[i])
			}
		}()
	}
	for i := range runs {
		next <- i
	}
	close(next)
	wg.Wait()
	verdictOf := make(map[execRun]string, len(runs))
	for i, r := range runs {
		verdictOf[r] = verdicts[i]
	}

	refused := map[execConfig]map[string]string{}
	out := map[string]map[string]execVerdict{}
	for _, tg := range ddlcorpus.Targets {
		name := tg.String()
		cfg, err := execConfigOf(c, tg)
		if err != nil {
			return nil, err
		}
		if refused[cfg] == nil {
			refused[cfg] = fixtureRefusals(cfg, fixtures[cfg.fixture])
		}
		vs := map[string]execVerdict{}
		for id, v := range refused[cfg] {
			vs[id] = execVerdict{"ok", v}
		}
		for id, r := range runOf[name] {
			vs[id] = execVerdict{enginecorpus.ResultOf(answers.Text[id][name]), verdictOf[r]}
		}
		out[name] = vs
	}
	return out, nil
}

// newCorpusCatalog is a catalog of cfg's version and
// lower_case_table_names holding the fixture.
func newCorpusCatalog(cfg execConfig, fixture []enginecorpus.FixtureFile) *Catalog {
	c := New()
	c.SetVersion(cfg.version)
	c.SetLowerCaseTableNames(cfg.lowerCaseTableNames)
	for _, f := range fixture {
		_, _ = c.Exec(f.Text, &ExecOptions{ContinueOnError: true})
	}
	return c
}

// fixtureRefusals returns omni's verdict on each statement of the fixture it
// refuses, by file and line.
func fixtureRefusals(cfg execConfig, fixture []enginecorpus.FixtureFile) map[string]string {
	out := map[string]string{}
	c := New()
	c.SetVersion(cfg.version)
	c.SetLowerCaseTableNames(cfg.lowerCaseTableNames)
	for _, f := range fixture {
		res, err := c.Exec(f.Text, &ExecOptions{ContinueOnError: true})
		if err != nil {
			out["fixture/"+f.Name] = errorVerdict(err)
			continue
		}
		for _, x := range res {
			if x.Error != nil {
				out[fmt.Sprintf("fixture/%s:%d", f.Name, x.Line)] = errorVerdict(x.Error)
			}
		}
	}
	return out
}

// judgeRun runs a case's setup and statement on a catalog holding the
// fixture, as the recording ran them on a fixture built again for the case.
func judgeRun(fixture []enginecorpus.FixtureFile, r execRun) string {
	c := newCorpusCatalog(r.config, fixture)
	if r.setup != "" {
		for _, s := range strings.Split(r.setup, "\x00") {
			if v := execOmni(c, s); v != "ok" && v != "skip" {
				return "setup:" + v
			}
		}
	}
	return execOmni(c, r.statement)
}

// execOmni is omni's verdict on sql: the first statement Exec refuses, else
// "skip" when it runs none of them, else "ok".
func execOmni(c *Catalog, sql string) (v string) {
	defer func() {
		if recover() != nil {
			v = "panic"
		}
	}()
	res, err := c.Exec(sql, nil)
	if err != nil {
		return errorVerdict(err)
	}
	ran := false
	for _, x := range res {
		if x.Error != nil {
			return errorVerdict(x.Error)
		}
		ran = ran || !x.Skipped
	}
	if !ran {
		return "skip"
	}
	return "ok"
}

func errorVerdict(err error) string {
	var refusal *Error
	var syntax *mysqlparser.ParseError
	switch {
	case errors.As(err, &refusal) && refusal.Code > 0:
		return strconv.Itoa(refusal.Code)
	case errors.As(err, &syntax):
		return parseCode(syntax)
	default:
		return "error"
	}
}

// execVerdictsHeader opens omni.tsv.
const execVerdictsHeader = "id\ttargets\tmysql\tomni"

// profileReleases are the releases each profile has targets on, oldest
// first.
var profileReleases = func() map[string][]string {
	out := map[string][]string{}
	for _, tg := range ddlcorpus.Targets {
		out[tg.Profile] = append(out[tg.Profile], tg.Release.String())
	}
	return out
}()

// readExecVerdicts reads omni.tsv: case id -> target -> verdict. A file that
// does not exist reads as empty.
func readExecVerdicts(path string) (map[string]map[string]execVerdict, error) {
	out := map[string]map[string]execVerdict{}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if n == 1 {
			if line != execVerdictsHeader {
				return nil, fmt.Errorf("%s:1: header %q, want %q", path, line, execVerdictsHeader)
			}
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return nil, fmt.Errorf("%s:%d: %d columns, want 4", path, n, len(cols))
		}
		targets, err := parseExecTargets(cols[1])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		if out[cols[0]] == nil {
			out[cols[0]] = map[string]execVerdict{}
		}
		for _, tg := range targets {
			if _, dup := out[cols[0]][tg]; dup {
				return nil, fmt.Errorf("%s:%d: %s on %s is in two rows", path, n, cols[0], tg)
			}
			out[cols[0]][tg] = execVerdict{cols[2], cols[3]}
		}
	}
	return out, sc.Err()
}

// parseExecTargets reads "8.0.46/lctn1", or "5.7.16-9.7.4/lctn0,lctn1":
// the targets of each profile named from one release to another.
func parseExecTargets(s string) ([]string, error) {
	releases, profiles, ok := strings.Cut(s, "/")
	if !ok {
		return nil, fmt.Errorf("targets %q", s)
	}
	from, to, ok := strings.Cut(releases, "-")
	if !ok {
		to = from
	}
	var out []string
	for _, profile := range strings.Split(profiles, ",") {
		list := profileReleases[profile]
		i, j := slices.Index(list, from), slices.Index(list, to)
		if i < 0 || j < i {
			return nil, fmt.Errorf("targets %q", s)
		}
		for _, r := range list[i : j+1] {
			out = append(out, r+"/"+profile)
		}
	}
	return out, nil
}

// writeExecVerdicts writes omni.tsv: a row for each run of a profile's
// neighboring releases on which a case's verdicts are the same, shared by
// the profiles whose run spans the same releases with the same verdicts, in
// the order of the ids and the profiles.
func writeExecVerdicts(path string, vs map[string]map[string]execVerdict) error {
	ids := make([]string, 0, len(vs))
	for id := range vs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	type run struct {
		releases string
		v        execVerdict
	}
	var b strings.Builder
	b.WriteString(execVerdictsHeader + "\n")
	for _, id := range ids {
		var runs []run
		profiles := map[run][]string{}
		for _, profile := range ddlcorpus.Profiles {
			list := profileReleases[profile]
			for i := 0; i < len(list); {
				v, ok := vs[id][list[i]+"/"+profile]
				if !ok {
					i++
					continue
				}
				j := i
				for j+1 < len(list) {
					w, ok := vs[id][list[j+1]+"/"+profile]
					if !ok || w != v {
						break
					}
					j++
				}
				r := run{releases: list[i], v: v}
				if j > i {
					r.releases += "-" + list[j]
				}
				if profiles[r] == nil {
					runs = append(runs, r)
				}
				profiles[r] = append(profiles[r], profile)
				i = j + 1
			}
		}
		for _, r := range runs {
			fmt.Fprintf(&b, "%s\t%s/%s\t%s\t%s\n", id, r.releases, strings.Join(profiles[r], ","), r.v.engine, r.v.omni)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// reportExec fails the test with one problem and the lines it holds, the
// first of them in order.
func reportExec(t *testing.T, problem string, lines []string) {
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

// logExecTally logs how far omni agrees with each target.
func logExecTally(t *testing.T, now map[string]map[string]execVerdict) {
	t.Helper()
	var b strings.Builder
	b.WriteString("target         cases   agree  takes what MySQL refuses  refuses what MySQL takes  another error  runs nothing  refuses the setup\n")
	for _, target := range ddlcorpus.Targets {
		tg := target.String()
		var n, agree, takes, refuses, other, skips, setup int
		for _, v := range now[tg] {
			n++
			switch {
			case v.agrees():
				agree++
			case strings.HasPrefix(v.omni, "setup:"):
				setup++
			case v.omni == "skip":
				skips++
			case v.omni == "ok":
				takes++
			case v.engine == "ok":
				refuses++
			default:
				other++
			}
		}
		fmt.Fprintf(&b, "%-13s  %6d  %5.1f%%  %24d  %24d  %13d  %12d  %17d\n", tg, n, 100*float64(agree)/float64(n), takes, refuses, other, skips, setup)
	}
	t.Log("\n" + b.String())
}
