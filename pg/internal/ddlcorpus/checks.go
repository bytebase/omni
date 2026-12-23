package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// CheckRecording runs the checks that read one release's answers (design
// §7): each case does what its intent says, and no case is malformed.
// CheckCases runs them again on the committed answers, so an intent fixed
// after a recording needs no recording to be checked.
func CheckRecording(rec *Recording) []string {
	var problems []string
	for _, g := range rec.Cases {
		problems = append(problems, checkAnswer(rec.Release, g, rec.Answers[g.ID])...)
	}
	return problems
}

func checkAnswer(release int, g Generated, a *Answer) []string {
	var problems []string
	// The tree is read only while recording; the answer files do not keep it.
	if a.Tree != "" {
		if tree, err := ParseNodeTree(a.Tree); err != nil {
			problems = append(problems, fmt.Sprintf("tree: on PostgreSQL %d, %s: %v", release, g.ID, err))
		} else if n, named := Subcommands(tree), len(operationsOf(g.Op)); n > 1 && n != named {
			problems = append(problems, fmt.Sprintf("one operation: on PostgreSQL %d, %s runs %d subcommands and names %d operations (%s); write one subcommand, or name each subcommand's operation joined by \" + \" (design §5.1)", release, g.ID, n, named, g.Op))
		}
	}
	if g.Intent != "" && !intentHolds(g.Intent, a) {
		problems = append(problems, fmt.Sprintf("intent: on PostgreSQL %d, %s means %q, and the release answered %s", release, g.ID, g.Intent, summary(a)))
	}
	if syntaxError(a) && !(g.Mutation && g.Added) {
		problems = append(problems, fmt.Sprintf("syntax: on PostgreSQL %d, %s is not a statement the release parses: %s (position %s)\n   %s", release, g.ID, a.Message, position(a), g.Statement))
	}
	return problems
}

// Interaction reports whether a case's op names several operations, joined
// by " + ": a case about how subcommands interact. Coverage credits a site
// it shows to the one operation named whose group reaches the site, and to
// none when more do (design §5.1).
func Interaction(op string) bool { return strings.Contains(op, " + ") }

// operationsOf is the operations a case's op names.
func operationsOf(op string) []string { return strings.Split(op, " + ") }

// answerOf reads back from an answer's text what checkAnswer reads: the
// result, the site, the message, the position and how many rows changed.
// The routine is the site's function, which is what raised the error.
func answerOf(text string) *Answer {
	a := &Answer{}
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "result: ERROR "):
			a.Code = strings.TrimPrefix(l, "result: ERROR ")
		case strings.HasPrefix(l, "site: "):
			site, file, _ := strings.Cut(strings.TrimPrefix(l, "site: "), " (")
			a.Site, a.File = site, strings.TrimSuffix(file, ")")
			a.Routine = siteNumber.ReplaceAllString(site, "")
		case strings.HasPrefix(l, "message: "):
			msg := strings.TrimPrefix(l, "message: ")
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], messageIndent) {
				i++
				msg += "\n" + strings.TrimPrefix(lines[i], messageIndent)
			}
			a.Message = msg
		case strings.HasPrefix(l, "position: "):
			a.Lines = append(a.Lines, l)
		case strings.HasPrefix(l, "changes: ") && l != "changes: none":
			if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(l, "changes: "), " rows")); err == nil {
				a.Changes = make([]string, n)
			}
		}
	}
	return a
}

// messageIndent is how Text indents a message's continuation lines.
const messageIndent = "         "

// siteNumber is the #n that tells apart the sites of one function.
var siteNumber = regexp.MustCompile(`#[0-9]+$`)

func summary(a *Answer) string {
	if a.OK() {
		if len(a.Changes) == 0 {
			return "ok, changing nothing"
		}
		return fmt.Sprintf("ok, changing %d rows", len(a.Changes))
	}
	return fmt.Sprintf("ERROR %s from %s: %s", a.Code, a.Site, a.Message)
}

func position(a *Answer) string {
	for _, l := range a.Lines {
		if p, ok := strings.CutPrefix(l, "position: "); ok {
			return p
		}
	}
	return "-"
}

// syntaxError reports an error the grammar raised. 42601 alone does not
// decide it: 148 DDL sites raise 42601 for real checks. Nor does the
// routine alone: `duplicate trigger events specified` goes through the
// scanner's error routine as well.
func syntaxError(a *Answer) bool {
	return !a.OK() && a.Routine == "scanner_yyerror" && strings.HasPrefix(a.Message, "syntax error")
}

var functionPrefix = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*): `)

// intentHolds reports whether an answer is what an intent means.
func intentHolds(want string, a *Answer) bool {
	switch want {
	case "success":
		return a.OK() && len(a.Changes) > 0
	case "skip":
		return a.OK() && len(a.Changes) == 0
	}
	if a.OK() {
		return false
	}
	format := want
	if m := functionPrefix.FindStringSubmatch(want); m != nil {
		if a.Routine != m[1] {
			return false
		}
		format = want[len(m[0]):]
	}
	return formatRegexp(format).MatchString(a.Message)
}

var conversion = regexp.MustCompile(`%%|%[-+ #0]*[0-9*]*(?:\.[0-9*]+)?(?:hh|h|ll|l|z|j|t|L|q)?[diouxXeEfgGcspm]`)

// formatRegexp matches the messages a printf format writes.
func formatRegexp(format string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, m := range conversion.FindAllStringIndex(format, -1) {
		b.WriteString(regexp.QuoteMeta(format[last:m[0]]))
		if format[m[0]:m[1]] == "%%" {
			b.WriteString("%")
		} else {
			b.WriteString("(?s:.*?)")
		}
		last = m[1]
	}
	b.WriteString(regexp.QuoteMeta(format[last:]))
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// head is the lines of an answer that say what ran: its setup and its
// statement.
func head(text string) string {
	i := strings.Index(text, "\nresult: ")
	if i < 0 {
		return text
	}
	return text[:i+1]
}

// CheckFixture holds a recording to the fixture check: when the fixture
// changed and nothing else did, the new baseline only adds rows to the old,
// and every case that runs what it ran before answers as it did.
func CheckFixture(c *Corpus, dir string, old *Answers, rec *Recording) []string {
	if old.Fixture == "" || old.Fixture == c.FixtureHash() || old.Readout != ReadoutRevision {
		// Answers read otherwise than a recording now reads tell nothing
		// about what the fixture changed.
		return nil
	}
	var problems []string
	if prev := ReadBaseline(dir, rec.Release); prev != "" {
		have := map[string]bool{}
		for _, e := range entries(rec.Baseline) {
			have[e] = true
		}
		for _, e := range entries(prev) {
			if !have[e] {
				first, _, _ := strings.Cut(e, "\n")
				problems = append(problems, fmt.Sprintf("fixture: on PostgreSQL %d the fixture change removed or changed a baseline row: %s", rec.Release, first))
			}
		}
	}
	for _, g := range rec.Cases {
		prev, ok := old.Text[g.ID][targetName(rec.Release)]
		if !ok {
			continue
		}
		now := rec.Answers[g.ID].Text()
		if head(prev) == head(now) && prev != now {
			problems = append(problems, fmt.Sprintf("fixture: on PostgreSQL %d the fixture change changed the answer of %s, which runs what it ran before:\n%s", rec.Release, g.ID, lineDiff(prev, now)))
		}
	}
	seen := map[string]bool{}
	for _, g := range rec.Cases {
		key := ddlcorpus.SetupKey(g.Setup)
		prev, ok := old.Setups[g.Family][key][targetName(rec.Release)]
		if !ok || seen[g.Family+key] {
			continue
		}
		seen[g.Family+key] = true
		if now := rec.Answers[g.ID].SetupText(); prev != now {
			problems = append(problems, fmt.Sprintf("fixture: on PostgreSQL %d the fixture change changed what the setup of %s changes:\n%s", rec.Release, g.ID, lineDiff(prev, now)))
		}
	}
	return problems
}

// VerifyRecording compares a release's recording with what the corpus
// directory holds for it, as OMNI_RECORD=verify asks: every file a
// recording writes for the release (its answers, the setups' changes, the
// baseline and the objects) must come out as committed.
func VerifyRecording(dir string, old *Answers, rec *Recording) []string {
	var problems []string
	r, t := rec.Release, targetName(rec.Release)
	ran := map[string]bool{}
	setups := map[string]bool{} // family + setup key
	for _, g := range rec.Cases {
		ran[g.ID] = true
		ans := rec.Answers[g.ID]
		if want, ok := old.Text[g.ID][t]; !ok {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d answers %s, which the answer files do not hold", r, g.ID))
		} else if got := ans.Text(); want != got {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d answers %s otherwise than the answer files hold:\n%s", r, g.ID, lineDiff(want, got)))
		}
		if len(g.Setup) == 0 {
			continue
		}
		key := ddlcorpus.SetupKey(g.Setup)
		if setups[g.Family+key] {
			continue
		}
		setups[g.Family+key] = true
		if want, ok := old.Setups[g.Family][key][t]; !ok {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d runs the setup of %s, which setups/%s.txt does not hold", r, g.ID, g.Family))
		} else if got := ans.SetupText(); want != got {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d changes the catalogs with the setup of %s otherwise than setups/%s.txt holds:\n%s", r, g.ID, g.Family, lineDiff(want, got)))
		}
	}
	// Of a recording of some cases, only those it was asked for are stale,
	// and only the setups no other case runs.
	asked := func(id string) bool { return rec.Match == nil || rec.Match.MatchString(id) }
	var stale []string
	for id, byRelease := range old.Text {
		text, ok := byRelease[t]
		if !ok {
			continue
		}
		if !asked(id) {
			setups[old.Family[id]+ddlcorpus.SetupKeyOf(text)] = true
		} else if !ran[id] {
			stale = append(stale, fmt.Sprintf("the answer files hold an answer of PostgreSQL %d to %s, which it no longer runs", r, id))
		}
	}
	for fam, bySetup := range old.Setups {
		for key, byRelease := range bySetup {
			if _, ok := byRelease[t]; ok && !setups[fam+key] {
				first, _, _ := strings.Cut(strings.TrimPrefix(key, ddlcorpus.SetupPrefix), "\n")
				stale = append(stale, fmt.Sprintf("setups/%s.txt holds a setup on PostgreSQL %d that it no longer runs: %s", fam, r, first))
			}
		}
	}
	sort.Strings(stale)
	problems = append(problems, stale...)
	return append(problems, CheckReleaseFiles(dir, rec)...)
}

// CheckSelection reports, of a recording of some cases, each case it was
// not asked for whose presence on its release the answer files do not
// hold: one the release now runs, or one it no longer does. Generating the
// cases asked for can change which others run, as when a new case runs
// what another case's mutation ran and Generate drops the mutation, and
// an answer of such a case would be missing or stale, so the recording is
// refused until it is asked for them too.
func CheckSelection(old *Answers, rec *Recording) []string {
	if rec.Match == nil {
		return nil
	}
	r, t := rec.Release, targetName(rec.Release)
	unasked := map[string]bool{}
	var problems []string
	for _, id := range rec.Unasked {
		unasked[id] = true
		if _, ok := old.Text[id][t]; !ok {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d now runs %s, which the recording was not asked for: ask for it too", r, id))
		}
	}
	for id, byRelease := range old.Text {
		if _, ok := byRelease[t]; ok && !unasked[id] && !rec.Match.MatchString(id) {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d no longer runs %s, which the recording was not asked for: ask for it too", r, id))
		}
	}
	sort.Strings(problems)
	return problems
}

// entries splits a rendering into its rows: a header line and the indented
// lines under it.
func entries(text string) []string {
	var out []string
	var cur strings.Builder
	for _, l := range strings.SplitAfter(text, "\n") {
		if l != "" && !strings.HasPrefix(l, " ") && cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
		cur.WriteString(l)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// CheckCases regenerates every case from the templates and each release's
// committed objects, with no server, and fails unless the answer files hold
// an answer to each, for what it runs, and to nothing else: a template or a
// generator changed without a recording leaves answers to statements no
// case runs.
func CheckCases(c *Corpus, dir string) []string {
	answers, err := ReadAnswers(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	// Answers recorded on another fixture, or read otherwise than a
	// readout now reads, are not this corpus's answers even where every
	// case still finds one.
	if answers.Fixture != "" && answers.Fixture != c.FixtureHash() {
		problems = append(problems, fmt.Sprintf("the fixture changed since the answers were recorded (index.tsv: fixture %s, now %s): record every release again", answers.Fixture, c.FixtureHash()))
	}
	if answers.Fixture != "" && answers.Readout != ReadoutRevision {
		problems = append(problems, fmt.Sprintf("the readout changed since the answers were recorded (index.tsv: readout %d, now %d): record every release again", answers.Readout, ReadoutRevision))
	}
	generated := map[string]map[string]bool{}
	setups := map[string]map[string]map[string]bool{} // family -> setup -> releases an answer ran it on
	for _, r := range Releases {
		t := targetName(r)
		path := objectsPath(dir, r)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		objs, err := ReadObjects(path)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		cases, err := c.Generate(r, objs)
		if err != nil {
			problems = append(problems, fmt.Sprintf("PostgreSQL %d: %v", r, err))
			continue
		}
		for _, g := range cases {
			if generated[g.ID] == nil {
				generated[g.ID] = map[string]bool{}
			}
			generated[g.ID][t] = true
			text, ok := answers.Text[g.ID][t]
			want := ddlcorpus.Head(g.Setup, g.Statement)
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("PostgreSQL %d has no answer to %s", r, g.ID))
			case head(text) != want:
				problems = append(problems, fmt.Sprintf("PostgreSQL %d answered %s for another statement:\n%s", r, g.ID, lineDiff(head(text), want)))
			default:
				problems = append(problems, checkAnswer(r, g, answerOf(text))...)
				if len(g.Setup) == 0 {
					break
				}
				key := ddlcorpus.SetupKey(g.Setup)
				if setups[g.Family] == nil {
					setups[g.Family] = map[string]map[string]bool{}
				}
				if setups[g.Family][key] == nil {
					setups[g.Family][key] = map[string]bool{}
				}
				setups[g.Family][key][t] = true
				if _, ok := answers.Setups[g.Family][key][t]; !ok {
					problems = append(problems, fmt.Sprintf("PostgreSQL %d has no record of what the setup of %s changed (setups/%s.txt)", r, g.ID, g.Family))
				}
			}
		}
	}
	for fam, bySetup := range answers.Setups {
		for key, byRelease := range bySetup {
			for r := range byRelease {
				if !setups[fam][key][r] {
					first, _, _ := strings.Cut(strings.TrimPrefix(key, ddlcorpus.SetupPrefix), "\n")
					problems = append(problems, fmt.Sprintf("setups/%s.txt holds a setup on PostgreSQL %s that no answer there ran: %s", fam, r, first))
				}
			}
		}
	}
	var stale []string
	for id, byRelease := range answers.Text {
		for r := range byRelease {
			if !generated[id][r] {
				stale = append(stale, fmt.Sprintf("PostgreSQL %s answers %s, which no case runs there", r, id))
			}
		}
	}
	sort.Strings(stale)
	return append(problems, stale...)
}

// CheckOperations fails a case whose operation is not an in-scope operation
// of a release it runs on, as the operation tables in opsDir
// (pg/testdata/ddl/<tag>/operations.tsv, from pg/internal/pgsource) name
// them. The cases and the tables are both committed, so this needs no
// server.
func CheckOperations(c *Corpus, opsDir string) []string {
	tags, err := os.ReadDir(opsDir)
	if err != nil {
		return []string{err.Error()}
	}
	inScope := map[int]map[string]bool{}
	for _, d := range tags {
		var major, minor int
		if _, err := fmt.Sscanf(d.Name(), "REL_%d_%d", &major, &minor); err != nil {
			continue
		}
		ops := map[string]bool{}
		if err := ddlcorpus.ReadTSV(filepath.Join(opsDir, d.Name(), "operations.tsv"), 13, func(_ int, cells []string) error {
			ops[cells[0]] = cells[5] == "yes"
			return nil
		}); err != nil {
			return []string{err.Error()}
		}
		inScope[major] = ops
	}
	var problems []string
	for _, fam := range c.Families {
		for _, cs := range fam.Cases {
			for _, r := range Releases {
				if !cs.Releases.Has(versionOf(r)) {
					continue
				}
				ops, ok := inScope[r]
				if !ok {
					problems = append(problems, fmt.Sprintf("%s has no operation table for PostgreSQL %d", opsDir, r))
					continue
				}
				for _, op := range operationsOf(cs.Op) {
					if !ops[op] {
						problems = append(problems, fmt.Sprintf("cases/%s.tsv:%d: %s's operation %q is not an in-scope operation of PostgreSQL %d", fam.Name, cs.Line, cs.ID, op, r))
					}
				}
			}
		}
	}
	return dedupeStrings(problems)
}

func dedupeStrings(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
