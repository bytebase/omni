// Package span holds an engine's query span analysis to its span.tsv: for
// each query of a corpus, in a session on a starting schema, what omni's
// analysis answers and what the engine states about the same query. A query
// has a row for each aspect a span answers (Aspects): its output column
// names, each output column's lineage, and the tables it reads.
//
// The engine's side of every row is a conversation: build the fixture, run
// the query, read what the engine says it read. The engine's test holds it on
// a tape (enginetest/tape), so a replay reads the answers and starts no
// server, a recording (OMNI_RECORD=1) asks the pinned server and writes both
// the tape and the file's expected column, and a verification
// (OMNI_RECORD=verify) asks the pinned server again, fails on any difference
// from the committed files, and writes nothing. It is simulate's design
// (docs/specs/2026-11-11-engine-compatibility-without-servers-design.md §3)
// applied to the analysis layer.
package span

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/compat"
)

var show = flag.String("span-show", "", "print omni's and the engine's whole answers for the span.tsv rows whose fixture, session or statement holds this text")

// maxReported caps the rows one failure prints.
const maxReported = 25

// Where every engine's analysis package keeps its suite. Tests run in their
// package directory.
const (
	spanFile    = "testdata/span.tsv"
	queriesFile = "testdata/span/queries.sql"
	// fixturesDir holds the starting schemas: <name>.sql, the DDL that builds
	// one in an empty catalog.
	fixturesDir = "testdata/span/fixtures"
)

// A Query is one statement of the corpus, run in a session on a fixture.
type Query struct {
	Fixture   string
	Session   string
	Statement string
}

// ReadQueries reads testdata/span/queries.sql: one query per line, on the
// fixture and in the session the last "-- fixture:" and "-- session:" lines
// name. Other lines starting "--" are comments.
func ReadQueries(t testing.TB) []Query {
	t.Helper()
	f, err := os.Open(queriesFile)
	if err != nil {
		t.Fatalf("%v", err)
	}
	defer f.Close()
	var (
		out              []Query
		fixture, session string
	)
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "":
		case strings.HasPrefix(line, "-- fixture:"):
			fixture = strings.TrimSpace(strings.TrimPrefix(line, "-- fixture:"))
		case strings.HasPrefix(line, "-- session:"):
			session = strings.TrimSpace(strings.TrimPrefix(line, "-- session:"))
		case strings.HasPrefix(line, "--"):
		case fixture == "" || session == "":
			t.Fatalf("%s:%d: a query before the -- fixture: and -- session: lines", queriesFile, n)
		default:
			out = append(out, Query{Fixture: fixture, Session: session, Statement: line})
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("%s: %v", queriesFile, err)
	}
	return out
}

// An Answer is one side's span of a query.
type Answer struct {
	// Error names why there is no span: the engine's error name for a query
	// it refuses, or what omni's analysis failed with. Empty for a span.
	Error string
	// Results is the output column names, in order.
	Results []string
	// Lineage is, for each output column, its source columns as
	// catalog.schema.table.column, in any order. An engine's answer may
	// hold Unstated among a column's sources, where it does not say them
	// all.
	Lineage [][]string
	// Tables is the tables and views read, as catalog.schema.table, in any
	// order. An engine's answer may hold Unstated, where it does not name
	// them all.
	Tables []string
}

// AnswerOf is the answer a span omni resolved gives. Its tables include the
// ones its views read, which an engine's plan names. A linked server is not
// part of a name.
func AnswerOf(resolved *analysis.ResolvedSpan) Answer {
	var a Answer
	for _, read := range []analysis.ColumnSet{resolved.SourceColumns, resolved.TablesBehindViews} {
		for c := range read {
			c.Server, c.Column = "", ""
			a.Tables = append(a.Tables, c.String())
		}
	}
	for _, r := range resolved.Results {
		a.Results = append(a.Results, r.Name)
		var sources []string
		for c := range r.SourceColumns {
			c.Server = ""
			sources = append(sources, c.String())
		}
		a.Lineage = append(a.Lineage, sources)
	}
	return a
}

// Cell renders one aspect of the answer as a span.tsv cell.
func (a Answer) Cell(aspect string) string {
	if a.Error != "" {
		return "error:" + oneLine(a.Error)
	}
	switch aspect {
	case Results:
		names := make([]string, len(a.Results))
		for i, n := range a.Results {
			if n == "" {
				n = `""`
			}
			names[i] = oneLine(n)
		}
		return orNone(strings.Join(names, ", "))
	case Lineage:
		cols := make([]string, len(a.Lineage))
		for i, sources := range a.Lineage {
			cols[i] = orNone(strings.Join(sorted(sources), " "))
		}
		return orNone(strings.Join(cols, " | "))
	case Tables:
		return orNone(strings.Join(sorted(a.Tables), ", "))
	}
	panic("span: unknown aspect " + aspect)
}

// sorted returns the distinct values of list in order.
func sorted(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}

func orNone(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// oneLine keeps a cell on its line: a tab or a newline in a name would split
// the row.
func oneLine(s string) string {
	return strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`).Replace(s)
}

// A Suite is one engine's span.tsv and what checks it. S is the schema the
// engine stored for a fixture, which omni resolves the queries against.
type Suite[S any] struct {
	// Pins is the engine's pins.tsv; the PinRole row (default "default") is
	// the pin Expected was recorded at.
	Pins    string
	PinRole string
	// Queries are the queries the file must hold rows for, in order.
	Queries []Query
	// Omni is omni's span of a query.
	Omni func(stored S, session, statement string) Answer
	// Engine opens the engine. Check calls it after its checks of the file, so
	// a stale file does not also fail as a tape the test left unread.
	Engine func(t testing.TB) Engine[S]
}

// An Engine answers a suite's queries. It runs in a replay too, where a tape
// answers: what it sends must depend on its arguments alone. An error means no
// answer, never a refusal.
type Engine[S any] struct {
	// Build builds a fixture from its DDL, in place of the one before it, and
	// returns the schema the engine stored. A fixture is built again when the
	// queries return to it.
	Build func(ddl string) (S, error)
	// Ask asks about one query on the fixture built last.
	Ask func(stored S, session, statement string) (Answer, error)
}

// Check holds omni to the suite's span.tsv, as simulate.Check holds a
// catalog to its simulate.tsv. A row passes when omni still gives the answer
// its omni cell records: an agreement (Agrees), or a known difference. It fails when
// omni's answer moved: a row that agreed and no longer does is a regression,
// and any other move is committed with -update-compat. The test also fails
// when the engine's answer is not the one the row records.
func Check[S any](t *testing.T, s Suite[S]) {
	t.Helper()
	check(t, s)
}

func check[S any](t testing.TB, s Suite[S]) {
	t.Helper()
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatalf("%v", err)
	}
	if mode == enginetest.ModeVerify && compat.Updating() {
		t.Fatalf("-update-compat cannot be combined with %s=verify: verification writes nothing", enginetest.RecordEnv)
	}
	role := s.PinRole
	if role == "" {
		role = "default"
	}
	pin, err := enginetest.LoadPin(s.Pins, role)
	if err != nil {
		t.Fatalf("%v", err)
	}
	recording := mode == enginetest.ModeRecord
	verifying := mode == enginetest.ModeVerify
	run := enginetest.RunCommand(t)
	record := enginetest.RecordCommand(t)
	changed := false
	f, err := ReadFile(spanFile)
	switch {
	case errors.Is(err, os.ErrNotExist) && recording:
		f, changed = &File{}, true
	case errors.Is(err, os.ErrNotExist):
		t.Fatalf("no %s. Record it:\n  %s", spanFile, record)
	case err != nil:
		t.Fatalf("%v", err)
	}

	merged, added, removed := merge(f.Rows, s.Queries)
	if added+removed > 0 {
		if !recording {
			t.Fatalf("%s: its rows are not the suite's queries: %d to add, %d to remove. Record them:\n  %s", spanFile, added, removed, record)
		}
		t.Logf("%s: %d rows added, %d removed", spanFile, added, removed)
		f.Rows, changed = merged, true
	}

	if f.Pin != pin.String() {
		if !recording {
			t.Fatalf("%s was recorded at pin %q, but %s pins %q. Record it:\n  %s", spanFile, f.Pin, s.Pins, pin, record)
		}
		for i := range f.Rows {
			f.Rows[i].Expected, f.Rows[i].Source = Unjudged, noSource
		}
		f.Pin, changed = pin.String(), true
	}

	if !recording {
		var unjudged []string
		for _, r := range f.Rows {
			if r.Expected == Unjudged || r.Omni == Unjudged {
				unjudged = append(unjudged, fmt.Sprintf("%s: no engine has answered:\n    %s\n", r.where(spanFile), r.Statement))
			}
		}
		if len(unjudged) > 0 {
			t.Fatalf("%s", summary("not judged yet. Record them:\n  "+record, unjudged))
		}
	}

	fixtures := map[string]string{}
	for _, r := range f.Rows {
		if _, ok := fixtures[r.Fixture]; ok {
			continue
		}
		path := filepath.Join(fixturesDir, r.Fixture+".sql")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s names fixture %s: %v", r.where(spanFile), r.Fixture, err)
		}
		fixtures[r.Fixture] = strings.TrimSpace(string(b))
	}

	engine := s.Engine(t)
	var (
		stored S
		built  string
	)
	tally := map[string]*counts{}
	var moved, closed, shifted, unsaid, regressed []string
	for i := 0; i < len(f.Rows); {
		// The rows of one query are consecutive, one per aspect.
		first := f.Rows[i]
		if built != first.Fixture {
			if stored, err = engine.Build(fixtures[first.Fixture]); err != nil {
				t.Fatalf("%s: build the fixture: %v", first.where(spanFile), err)
			}
			built = first.Fixture
		}
		answer, err := engine.Ask(stored, first.Session, first.Statement)
		if err != nil {
			t.Fatalf("%s: the engine gave no answer: %v\n    %s", first.where(spanFile), err, first.Statement)
		}
		omni := s.Omni(stored, first.Session, first.Statement)
		if *show != "" && strings.Contains(first.Fixture+"\t"+first.Session+"\t"+first.Statement, *show) {
			t.Logf("%s\n  omni:   %+v\n  engine: %+v", first.Statement, omni, answer)
		}
		for ; i < len(f.Rows) && sameQuery(f.Rows[i], first); i++ {
			r := &f.Rows[i]
			got := answer.Cell(r.Aspect)
			switch {
			case got == r.Expected:
			case recording && r.Expected == Unjudged:
				r.Expected, r.Source, changed = got, compat.SourceEngine, true
			case recording:
				moved = append(moved, fmt.Sprintf("%s: the engine now answers %s, and the row records %s at the same pin:\n    %s\n", r.where(spanFile), got, r.Expected, r.Statement))
			case verifying:
				moved = append(moved, fmt.Sprintf("%s: the engine now answers %s, and the row records %s:\n    %s\n", r.where(spanFile), got, r.Expected, r.Statement))
			default:
				moved = append(moved, fmt.Sprintf("%s: the tape answers %s, and the row records %s:\n    %s\n", r.where(spanFile), got, r.Expected, r.Statement))
			}

			now := omni.Cell(r.Aspect)
			if recording && r.Omni == Unjudged {
				r.Omni, changed = now, true
			}
			was := fmt.Sprintf("    the row records omni %s\n", r.Omni)
			agrees := Agrees(r.Aspect, now, r.Expected)
			switch {
			case now == r.Omni:
			case Agrees(r.Aspect, r.Omni, r.Expected) && !agrees:
				regressed = append(regressed, r.describe(spanFile, now)+was)
			case compat.Updating():
				r.Omni, changed = now, true
			case Agrees(r.Aspect, r.Omni, r.Expected):
				// Both answers agree: omni moved where the engine states nothing.
				unsaid = append(unsaid, r.describe(spanFile, now)+was)
			case agrees:
				closed = append(closed, r.describe(spanFile, now))
			default:
				shifted = append(shifted, r.describe(spanFile, now)+was)
			}
			n := tally[r.Aspect]
			if n == nil {
				n = &counts{}
				tally[r.Aspect] = n
			}
			n.rows++
			if agrees {
				n.agree++
			}
			if unstated(r.Expected) {
				n.unstated++
			}
		}
	}
	switch mode {
	case enginetest.ModeRecord:
		report(t, "an answer does not reproduce, so it cannot be replayed", moved)
	case enginetest.ModeVerify:
		report(t, "the engine's answer differs from the committed expected cell", moved)
	default:
		report(t, "the tape and the file disagree. Record them:\n  "+record, moved)
	}
	report(t, "a gap closed: omni now answers what the engine does. Commit it:\n  "+run+" -update-compat", closed)
	report(t, "a known difference is now another one. Commit it:\n  "+run+" -update-compat", shifted)
	report(t, "omni's answer moved where the engine states nothing, and still agrees. Commit it:\n  "+run+" -update-compat", unsaid)
	report(t, "a regression: omni agreed with the engine and no longer does", regressed)
	logTally(t, spanFile, f.Pin, tally)

	if changed {
		if verifying {
			t.Fatalf("span: internal error: verify mode attempted to write %s", spanFile)
		}
		if err := f.Write(spanFile); err != nil {
			t.Fatalf("%v", err)
		}
		t.Logf("wrote %s", spanFile)
	}
}

func sameQuery(a, b Row) bool {
	return a.Fixture == b.Fixture && a.Session == b.Session && a.Statement == b.Statement
}

// merge returns the rows the suite's queries need, one per aspect, in the
// queries' order. A row the file already holds keeps its answers; a new one
// is unjudged. added and removed count the rows that differ.
func merge(rows []Row, queries []Query) (merged []Row, added, removed int) {
	old := map[rowKey]Row{}
	for _, r := range rows {
		old[r.key()] = r
	}
	for _, q := range queries {
		for _, aspect := range Aspects {
			r := Row{Omni: Unjudged, Expected: Unjudged, Source: noSource, Fixture: q.Fixture, Session: q.Session, Aspect: aspect, Statement: q.Statement}
			if o, ok := old[r.key()]; ok {
				r = o
				delete(old, r.key())
			} else {
				added++
			}
			merged = append(merged, r)
		}
	}
	return merged, added, len(old)
}

func (r Row) where(path string) string {
	if r.line > 0 {
		return fmt.Sprintf("%s:%d: %s in %s on %s", path, r.line, r.Aspect, r.Session, r.Fixture)
	}
	return fmt.Sprintf("%s: %s in %s on %s", path, r.Aspect, r.Session, r.Fixture)
}

// describe renders one row and omni's answer on it now.
func (r Row) describe(path, now string) string {
	return fmt.Sprintf("%s: omni now answers %s, the engine %s:\n    %s\n", r.where(path), now, r.Expected, r.Statement)
}

// summary renders up to maxReported of rows, under what.
func summary(what string, rows []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d rows: %s\n", len(rows), what)
	for i, r := range rows {
		if i == maxReported {
			fmt.Fprintf(&b, "... and %d more\n", len(rows)-maxReported)
			break
		}
		b.WriteString(r)
	}
	return b.String()
}

func report(t testing.TB, what string, rows []string) {
	t.Helper()
	if len(rows) > 0 {
		t.Errorf("%s", summary(what, rows))
	}
}

// unstated counts the rows whose engine answer leaves something unstated
// (Unstated); they agree on what the engine does state.
type counts struct{ rows, agree, unstated int }

// logTally prints how many rows of each aspect agree, in one block.
func logTally(t testing.TB, path, pin string, tally map[string]*counts) {
	t.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, "%s at pin %s\n", path, pin)
	fmt.Fprintf(&b, "  %-8s %6s %6s %6s %8s\n", "aspect", "rows", "agree", "differ", "unstated")
	var sum counts
	for _, aspect := range Aspects {
		n := tally[aspect]
		if n == nil {
			continue
		}
		fmt.Fprintf(&b, "  %-8s %6d %6d %6d %8d\n", aspect, n.rows, n.agree, n.rows-n.agree, n.unstated)
		sum.rows += n.rows
		sum.agree += n.agree
		sum.unstated += n.unstated
	}
	fmt.Fprintf(&b, "  %-8s %6d %6d %6d %8d", "all", sum.rows, sum.agree, sum.rows-sum.agree, sum.unstated)
	t.Logf("%s", b.String())
}
