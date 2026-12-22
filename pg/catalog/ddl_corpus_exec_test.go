package catalog

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/pg/internal/ddlcorpus"
	"github.com/bytebase/omni/pg/parser"
)

// execVerdicts is where TestDDLCorpusExec keeps, for each case of the DDL
// corpus on each release, what PostgreSQL did with it and what omni's Exec
// does.
var execVerdicts = filepath.Join(ddlCorpus, "omni.tsv")

// TestDDLCorpusExec holds catalog.Exec, on each release from 12 to 18, to
// what that release did with each case of the DDL corpus: whether it took
// the statement, and the SQLSTATE it refused it with. Each release loads
// the fixture into NewWithVersion(release) with the recording's roles, and
// runs each case's setup and statement on a clone of it, as the recording
// ran them on a clone of the fixture database.
//
// omni.tsv records both verdicts of every case, with the releases they
// hold on. omni's is "ok", a SQLSTATE, among them one omni's parser carries
// for what the grammar refuses in an action, "syntax" for a statement omni's
// parser refuses as a syntax error, which agrees with 42601, "error" for a
// refusal with no SQLSTATE, "skip" for one Exec does not run, "panic", or
// "setup:" and one of those for a setup omni refuses, which leaves the case
// unjudged. A statement of the fixture that omni refuses is a row too, named
// for its file and line.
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
	answers, err := ddlcorpus.ReadAnswers(ddlCorpus)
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

	// Each release runs on its own catalogs, so the releases run at once.
	now := make([]map[string]execVerdict, len(ddlcorpus.Releases))
	errs := make([]error, len(ddlcorpus.Releases))
	var wg sync.WaitGroup
	for i, r := range ddlcorpus.Releases {
		wg.Add(1)
		go func() {
			defer wg.Done()
			now[i], errs[i] = judgeRelease(c, answers, r)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	old, err := readExecVerdicts(execVerdicts)
	if err != nil {
		t.Fatal(err)
	}
	next := map[string]map[int]execVerdict{}
	var unjudged, gone, moved, closed, shifted, restated, regressed []string
	changed := false
	keep := func(id string, r int, v execVerdict) {
		if next[id] == nil {
			next[id] = map[int]execVerdict{}
		}
		next[id][r] = v
	}
	for i, r := range ddlcorpus.Releases {
		for id, got := range now[i] {
			was, ok := old[id][r]
			switch {
			case !ok:
				unjudged = append(unjudged, fmt.Sprintf("%s on %d: PostgreSQL %s, omni %s", id, r, got.engine, got.omni))
				if recording {
					keep(id, r, got)
					changed = true
				}
				continue
			case got.engine != was.engine:
				moved = append(moved, fmt.Sprintf("%s on %d: PostgreSQL now %s, the row records %s", id, r, got.engine, was.engine))
				if recording {
					keep(id, r, got)
					changed = true
					continue
				}
			case got.omni == was.omni:
			case was.agrees() && got.agrees():
				// omni agrees in another form: a refusal its parser
				// carried as a syntax error now carries 42601 itself.
				if compat.Updating() {
					keep(id, r, got)
					changed = true
					continue
				}
				restated = append(restated, fmt.Sprintf("%s on %d: PostgreSQL %s, omni now %s, the row records %s", id, r, got.engine, got.omni, was.omni))
			case was.agrees():
				regressed = append(regressed, fmt.Sprintf("%s on %d: PostgreSQL %s, omni now %s", id, r, got.engine, got.omni))
			case compat.Updating():
				keep(id, r, got)
				changed = true
				continue
			case got.agrees():
				closed = append(closed, fmt.Sprintf("%s on %d: PostgreSQL %s, omni now %s, the row records %s", id, r, got.engine, got.omni, was.omni))
			default:
				shifted = append(shifted, fmt.Sprintf("%s on %d: PostgreSQL %s, omni now %s, the row records %s", id, r, got.engine, got.omni, was.omni))
			}
			keep(id, r, was)
		}
		for id, rs := range old {
			if v, ok := rs[r]; ok {
				if _, ok := now[i][id]; !ok {
					gone = append(gone, fmt.Sprintf("%s on %d", id, r))
					if recording {
						changed = true
					} else {
						keep(id, r, v)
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
		reportExec(t, "PostgreSQL's answer is not the one the row records, so a recording changed it. Judge again:\n  "+record, moved)
	}
	reportExec(t, "a difference closed: omni now does what PostgreSQL does. Commit it:\n  "+run+" -update-compat", closed)
	reportExec(t, "a known difference is now another one. Commit it:\n  "+run+" -update-compat", shifted)
	reportExec(t, "omni agrees with PostgreSQL in another form. Commit it:\n  "+run+" -update-compat", restated)
	reportExec(t, "a regression: omni agreed with PostgreSQL and no longer does", regressed)
	logExecTally(t, now)

	if changed && mode != enginetest.ModeVerify {
		if err := writeExecVerdicts(execVerdicts, next); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", execVerdicts)
	}
}

// An execVerdict is what PostgreSQL did with a case and what omni does.
type execVerdict struct{ engine, omni string }

func (v execVerdict) agrees() bool {
	return v.engine == v.omni || v.engine == "42601" && v.omni == "syntax"
}

// judgeRelease runs the corpus on a catalog of release r, and returns the
// verdicts of each case r answers, and of each statement of the fixture
// omni refuses.
func judgeRelease(c *ddlcorpus.Corpus, answers *ddlcorpus.Answers, r int) (map[string]execVerdict, error) {
	objs, err := ddlcorpus.ReadObjects(ddlcorpus.ObjectsPath(ddlCorpus, r))
	if err != nil {
		return nil, err
	}
	cases, err := c.Generate(r, objs)
	if err != nil {
		return nil, err
	}
	out := map[string]execVerdict{}
	base := NewWithVersion(Version(r))
	// Each case runs in a clone database of the fixture, which no case
	// names: a name qualified with any database the cases write is another
	// database's.
	base.databaseName = "ddl_corpus_clone"
	if v := execOmni(base, ddlcorpus.Roles); v != "ok" {
		return nil, fmt.Errorf("PostgreSQL %d: omni refuses the fixture's roles: %s", r, v)
	}
	for _, f := range c.FixtureFor(r) {
		res, err := base.Exec(f.Text, &ExecOptions{ContinueOnError: true})
		if err != nil {
			return nil, fmt.Errorf("PostgreSQL %d: fixture %s: %w", r, f.Name, err)
		}
		for _, x := range res {
			if x.Error != nil {
				out[fmt.Sprintf("fixture/%s:%d", f.Name, x.Line)] = execVerdict{"ok", errorVerdict(x.Error)}
			}
		}
	}
	for _, g := range cases {
		engine, ok := answers.Result(g.ID, r)
		if !ok {
			// TestDDLCorpus fails a case the answers do not answer.
			continue
		}
		out[g.ID] = execVerdict{engine, judgeCase(base.Clone(), g)}
	}
	return out, nil
}

// judgeCase runs a case's setup and statement on cat, as the recording ran
// them on a clone of the fixture database.
func judgeCase(cat *Catalog, g ddlcorpus.Generated) string {
	for _, s := range g.Setup {
		if v := execOmni(cat, s); v != "ok" && v != "skip" {
			return "setup:" + v
		}
	}
	return execOmni(cat, g.Statement)
}

// execOmni is omni's verdict on sql: the first statement Exec refuses, else
// "skip" when it runs none of them, else "ok".
func execOmni(cat *Catalog, sql string) (v string) {
	defer func() {
		if recover() != nil {
			v = "panic"
		}
	}()
	res, err := cat.Exec(sql, nil)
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
	var ce *Error
	var pe *parser.ParseError
	switch {
	case errors.As(err, &ce):
		return ce.Code
	case errors.As(err, &pe) && pe.Code != "" && pe.Code != "42601":
		// gram.y refuses some statements it parsed, in its actions, with
		// another SQLSTATE (MATCH PARTIAL's 0A000), and omni's parser
		// carries that code, as TestSimulation reads it.
		return pe.Code
	case errors.As(err, &pe):
		return "syntax"
	default:
		return "error"
	}
}

// execVerdictsHeader opens omni.tsv.
const execVerdictsHeader = "id\treleases\tpostgres\tomni"

// readExecVerdicts reads omni.tsv: case id -> release -> verdict. A file
// that does not exist reads as empty.
func readExecVerdicts(path string) (map[string]map[int]execVerdict, error) {
	out := map[string]map[int]execVerdict{}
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
		from, to, err := parseExecReleases(cols[1])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		if out[cols[0]] == nil {
			out[cols[0]] = map[int]execVerdict{}
		}
		for r := from; r <= to; r++ {
			if _, dup := out[cols[0]][r]; dup {
				return nil, fmt.Errorf("%s:%d: %s on %d is in two rows", path, n, cols[0], r)
			}
			out[cols[0]][r] = execVerdict{cols[2], cols[3]}
		}
	}
	return out, sc.Err()
}

// parseExecReleases reads "14" or "12-17".
func parseExecReleases(s string) (int, int, error) {
	a, b, ok := strings.Cut(s, "-")
	if !ok {
		b = a
	}
	from, err1 := strconv.Atoi(a)
	to, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil || from > to {
		return 0, 0, fmt.Errorf("releases %q", s)
	}
	return from, to, nil
}

// writeExecVerdicts writes omni.tsv: a row for each run of neighboring
// releases on which a case's verdicts are the same, in the order of the ids.
func writeExecVerdicts(path string, vs map[string]map[int]execVerdict) error {
	ids := make([]string, 0, len(vs))
	for id := range vs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var b strings.Builder
	b.WriteString(execVerdictsHeader + "\n")
	for _, id := range ids {
		rs := make([]int, 0, len(vs[id]))
		for r := range vs[id] {
			rs = append(rs, r)
		}
		slices.Sort(rs)
		for i := 0; i < len(rs); {
			j := i
			for j+1 < len(rs) && rs[j+1] == rs[j]+1 && vs[id][rs[j+1]] == vs[id][rs[i]] {
				j++
			}
			releases := strconv.Itoa(rs[i])
			if j > i {
				releases += "-" + strconv.Itoa(rs[j])
			}
			v := vs[id][rs[i]]
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", id, releases, v.engine, v.omni)
			i = j + 1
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

// logExecTally logs how far omni agrees with each release.
func logExecTally(t *testing.T, now []map[string]execVerdict) {
	t.Helper()
	var b strings.Builder
	b.WriteString("release   cases   agree  takes what PG refuses  refuses what PG takes  another SQLSTATE  runs nothing  refuses the setup\n")
	for i, r := range ddlcorpus.Releases {
		var n, agree, takes, refuses, other, skips, setup int
		for _, v := range now[i] {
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
		fmt.Fprintf(&b, "%7d  %6d  %5.1f%%  %21d  %21d  %16d  %12d  %17d\n", r, n, 100*float64(agree)/float64(n), takes, refuses, other, skips, setup)
	}
	t.Log("\n" + b.String())
}
