// Package compat holds an engine's parser to its compat.tsv: one row per
// statement, with omni's verdict and the judge's. A replay reads the file
// and needs no server; a recording (OMNI_RECORD=1) asks the judge for every
// row not judged yet and writes the answers; a verification (OMNI_RECORD=verify)
// asks the judge for every row, fails on any difference from the committed
// answers, and writes nothing.
package compat

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/grammar"
)

var updateCompat = flag.Bool("update-compat", false, "write omni cells that now equal their row's expected verdict")

// Updating reports whether the run was given -update-compat. enginetest/simulate
// reads it too: one flag commits the closed gaps of either file.
func Updating() bool { return *updateCompat }

// maxReported caps the rows one failure prints. Closing a grammar family
// moves dozens of rows at once, and a thousand like lines is not a report.
const maxReported = 25

// maxUnanswered is how many statements a recording lets the judge leave
// unanswered before it stops asking. A server that stopped answering will
// not start again.
const maxUnanswered = 10

// A Suite is one engine's compat.tsv and what checks it.
type Suite struct {
	// Path is the compat.tsv.
	Path string
	// Pins is the engine's pins.tsv; the PinRole row (defaulting to
	// "default") is the pin Expected was recorded at.
	Pins string
	// PinRole selects which row of Pins this suite checks against. When
	// empty, it defaults to "default".
	PinRole string
	// Grammar is the vendor's grammar, bison (.y) or ANTLR 4 (.g4), and
	// Tokens the engine's tokens.tsv. The generated rows of Path must be
	// what they generate.
	Grammar, Tokens string
	// Lexer is the lexer grammar an ANTLR parser grammar takes its tokens
	// from (options { tokenVocab = ...; }), where the vendor publishes the
	// two apart, as PartiQL's PartiQLTokens.g4 is. It is read with Grammar.
	Lexer string
	// More lists further ANTLR parser grammars read with Lexer, each
	// generating rows from its own first rule, which join Grammar's: a
	// second parser the engine runs on what the first hands it, as Doris's
	// legacy CUP parser, converted, reads the statements its ANTLR parser
	// does not plan. Two grammars that generate the same row fail.
	More []string
	// Defined names the conditions Grammar is built with, where one file
	// holds more than one grammar between %ifdef lines, as MariaDB's does
	// (grammar.Conditional).
	Defined []string
	// Omni returns omni's verdict on one statement.
	Omni func(sql string) string
	// Source names the judge: SourceEngine, SourceGrammar or SourceDocs.
	Source string
	// Judge is called in a recording (OMNI_RECORD=1) and in a verification
	// (OMNI_RECORD=verify), and returns the function that asks the judge about
	// one statement. It starts the server where there is one, and fails t
	// unless that server is pin. An error from the returned function means no
	// verdict, never a rejection.
	//
	// A SourceGrammar or SourceDocs suite has no Judge: a recognizer over
	// Grammar judges it (see recognizer), and since that needs no server,
	// every run asks it again and fails a row whose cell it no longer gives.
	Judge func(t testing.TB, pin enginetest.Pin) func(sql string) (string, error)
	// Parallel is how many statements Judge's function is asked about at once.
	// 0 asks one at a time. A judge behind a network, whose every answer is a
	// round trip, sets it; its function must then be safe for concurrent use.
	Parallel int
	// Vendor lists the vendor's files a grammar judge reads, as published:
	// the SHA-256 of their bytes, in this order, is the pin's digest, so a
	// grammar edited by hand, or bumped without its pin, fails. An engine
	// judged by a server leaves it empty: its digest is the image's.
	Vendor []string
	// JudgeRevision counts the changes to how Judge reads the engine's
	// answers that change a verdict, such as OracleVerdict learning that a
	// probe answered by the lexer says nothing. A revision above 0 is part
	// of the pin Path records ("<pin> judge <n>"), so raising it rejudges
	// every row as a pin bump does, and compatcheck holds the change to a
	// pin bump's rule: the recording, with no change to omni.
	JudgeRevision int
	// Overrides is the engine's grammar-overrides.tsv, for a SourceGrammar
	// or SourceDocs suite that has one: the statements its recognizer judges
	// wrongly, each with the engine's verdict, the source that gives it
	// and a cite (see Override).
	Overrides string
}

// Check holds omni to the suite's compat.tsv. A row passes when omni still
// gives the verdict its omni cell records: an agreement, or a known gap. A
// row fails when omni's verdict moved, and when it has not been judged. A
// row that agreed and no longer does is a regression. Any other move is
// committed with -update-compat: a gap that closed, and a known gap that is
// now another one, as when a parser that accepted what the judge rejects
// comes to reject it somewhere else (reject@<byte>).
func Check(t *testing.T, s Suite) {
	t.Helper()
	check(t, s)
}

func check(t testing.TB, s Suite) {
	t.Helper()
	mode, err := enginetest.RunMode()
	if err != nil {
		t.Fatalf("%v", err)
	}
	if mode == enginetest.ModeVerify && *updateCompat {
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
	if len(s.Vendor) > 0 {
		got, err := enginetest.FilesDigest(s.Vendor...)
		if err != nil {
			t.Fatalf("%v", err)
		}
		if got != pin.Digest {
			t.Fatalf("%s pins digest %s, and %s hash to %s: a vendor file changes only with its pin, to the release's own bytes",
				s.Pins, pin.Digest, strings.Join(s.Vendor, ", "), got)
		}
	}
	recording := mode == enginetest.ModeRecord
	verifying := mode == enginetest.ModeVerify
	run := enginetest.RunCommand(t)
	record := enginetest.RecordCommand(t)
	changed := false
	f, err := ReadFile(s.Path)
	switch {
	case errors.Is(err, os.ErrNotExist) && recording:
		// A recording starts an engine's file.
		f, changed = &File{}, true
	case errors.Is(err, os.ErrNotExist):
		t.Fatalf("no %s. Record it:\n  %s", s.Path, record)
	case err != nil:
		t.Fatalf("%v", err)
	}

	var g *grammar.Grammar
	if s.Grammar != "" {
		var generated []grammar.Row
		var uncovered []string
		g, generated, uncovered, err = generate(s.Grammar, s.Lexer, s.Tokens, s.Defined)
		if err != nil {
			t.Fatalf("generate rows from %s: %v", s.Grammar, err)
		}
		// A tokens.tsv row of the form (every site) or (every alternative)
		// names a rule of one of the suite's grammars, not necessarily of
		// each.
		absent := map[string]int{}
		for _, name := range g.EverySiteAbsent() {
			absent[name]++
		}
		for _, more := range s.More {
			gm, rows, unc, err := generate(more, s.Lexer, s.Tokens, nil)
			if err != nil {
				t.Fatalf("generate rows from %s: %v", more, err)
			}
			for _, name := range gm.EverySiteAbsent() {
				absent[name]++
			}
			generated, uncovered = append(generated, rows...), append(uncovered, unc...)
		}
		var nowhere []string
		for name, n := range absent {
			if n == 1+len(s.More) {
				nowhere = append(nowhere, name)
			}
		}
		if len(nowhere) > 0 {
			sort.Strings(nowhere)
			t.Fatalf("%s gives %s the form %s or %s, which only a rule takes, and no grammar of the suite has such a rule", s.Tokens, strings.Join(nowhere, ", "), grammar.EverySite, grammar.EveryAlternative)
		}
		if dup := repeated(generated); len(s.More) > 0 && dup != "" {
			t.Fatalf("%s and %s generate a row twice: %s", s.Grammar, strings.Join(s.More, ", "), dup)
		}
		if len(uncovered) > 0 {
			t.Logf("%d alternatives have no generated row and need a hand-added one: %s", len(uncovered), strings.Join(uncovered, ", "))
		}
		merged, added, removed := merge(f.Rows, generated)
		if len(added)+len(removed) > 0 {
			if !recording {
				t.Errorf("%s: the generated rows are not what %s generates: %d to add, %d to remove. Record them:\n  %s%s",
					s.Path, s.Grammar, len(added), len(removed), record, sample(added, removed))
			} else {
				t.Logf("%s: %d generated rows added, %d removed", s.Path, len(added), len(removed))
				f.Rows = merged
				changed = true
			}
		}
	}

	if want := s.recordedPin(pin); f.Pin != want {
		switch mode {
		case enginetest.ModeRecord:
			// Every expected cell describes the old server, or the old
			// reading of its answers: ask again.
			for i := range f.Rows {
				f.Rows[i].Expected, f.Rows[i].Source = Unjudged, noSource
			}
			f.Pin = want
			changed = true
		case enginetest.ModeVerify:
			t.Fatalf("%s was recorded at pin %q, but %s pins %q. Record it:\n  %s", s.Path, f.Pin, s.Pins, want, record)
		default:
			t.Errorf("%s was recorded at pin %q, but %s pins %q. Record it:\n  %s", s.Path, f.Pin, s.Pins, want, record)
		}
	}

	var recognize recognizeFunc
	if recognized(s.Source) {
		if len(s.More) > 0 {
			t.Fatalf("a %s suite is judged by a recognizer over its Grammar alone: More is for an engine's judge", s.Source)
		}
		if s.Judge != nil || g == nil {
			t.Fatalf("a %s suite is judged by a recognizer over its Grammar: give the Grammar and no Judge", s.Source)
		}
		recognize = recognizer(g, s.Source)
	} else if s.Overrides != "" {
		t.Fatalf("Overrides correct a recognizer, and a %s suite has none", s.Source)
	}
	var misplaced []string
	if s.Overrides != "" {
		overrides, err := ReadOverrides(s.Overrides)
		if err != nil {
			t.Fatalf("%v", err)
		}
		recognize, misplaced = overridden(recognize, s.Overrides, overrides, f.Rows)
	}

	if recording {
		n, err := judge(t, s, pin, f.Rows, recognize)
		if n > 0 {
			changed = true
		}
		if err != nil {
			t.Errorf("%v", err)
		}
	}

	var verified []string
	if verifying && recognize == nil {
		var unjudged []string
		for _, r := range f.Rows {
			if r.Expected == Unjudged || r.Omni == Unjudged {
				unjudged = append(unjudged, describe(s.Path, r, s.Omni(r.Statement)))
			}
		}
		if len(unjudged) > 0 {
			report(t, "not judged yet. Record them:\n  "+record, unjudged)
			return
		}
		var err error
		verified, err = verifyJudge(t, s, pin, f.Rows)
		if err != nil {
			t.Errorf("%v", err)
		}
	}

	// A recognizer needs no server, so its cells are checked on every run:
	// a grammar fix moves them, and a cell written by hand fails here.
	var moved []string
	if recognize != nil {
		rejudged := 0
		for i := range f.Rows {
			r := &f.Rows[i]
			if !recognized(r.Source) {
				continue
			}
			v, source, err := recognize(*r)
			if err != nil {
				moved = append(moved, fmt.Sprintf("%s: %s: %v:\n    %s\n", s.Path, r.Rule, err, r.Statement))
				continue
			}
			if v == r.Expected && source == r.Source {
				continue
			}
			if recording {
				r.Expected, r.Source = v, source
				rejudged++
				continue
			}
			moved = append(moved, fmt.Sprintf("%s: the %s judge now says %s, the row records %s (%s):\n    %s\n", describeRule(s.Path, *r), source, v, r.Expected, r.Source, r.Statement))
		}
		if rejudged > 0 {
			t.Logf("%s: the %s judge moved %d rows", s.Path, s.Source, rejudged)
			changed = true
		}
	}

	var tally tally
	var unjudged, closed, shifted, regressed []string
	for i := range f.Rows {
		r := &f.Rows[i]
		now := s.Omni(r.Statement)
		switch {
		case r.Expected == Unjudged || r.Omni == Unjudged:
			unjudged = append(unjudged, describe(s.Path, *r, now))
			tally.add(*r, now)
			continue
		case r.Expected == Undocumented:
			// The docs say nothing either way: whatever omni says passes,
			// and -update-compat keeps the cell current.
			if now != r.Omni && *updateCompat {
				r.Omni = now
				changed = true
			}
		case now == r.Omni:
		case r.Omni == r.Expected:
			regressed = append(regressed, describe(s.Path, *r, now)+fmt.Sprintf("    the row records omni %s\n", r.Omni))
		case *updateCompat:
			r.Omni = now
			changed = true
		case now == r.Expected:
			closed = append(closed, describe(s.Path, *r, now))
		default:
			shifted = append(shifted, describe(s.Path, *r, now)+fmt.Sprintf("    the row records omni %s\n", r.Omni))
		}
		tally.add(*r, now)
	}
	report(t, "not judged yet. Record them:\n  "+record, unjudged)
	report(t, "the judge's answer differs from the committed expected cell", verified)
	report(t, "the judge's cell is not what its recognizer gives: the grammar changed, or the cell was edited. Record them:\n  "+record, moved)
	report(t, "an override that corrects nothing", misplaced)
	report(t, "a gap closed: omni now says what the judge says. Commit it:\n  "+run+" -update-compat", closed)
	report(t, "a known gap is now another one. Commit it:\n  "+run+" -update-compat", shifted)
	report(t, "a regression: omni agreed with the judge and no longer does", regressed)
	tally.log(t, s.Path, f.Pin)

	if changed {
		if verifying {
			t.Fatalf("compat: internal error: verify mode attempted to write %s", s.Path)
		}
		if err := f.Write(s.Path); err != nil {
			t.Fatalf("%v", err)
		}
		t.Logf("wrote %s", s.Path)
	}
}

// recordedPin is the pin the suite's file records: the suite's pin, and
// the judge's revision where it has one.
func (s Suite) recordedPin(pin enginetest.Pin) string {
	if s.JudgeRevision > 0 {
		return pin.String() + " judge " + strconv.Itoa(s.JudgeRevision)
	}
	return pin.String()
}

// repeated returns the first rule and statement rows holds twice, or "".
func repeated(rows []grammar.Row) string {
	seen := map[grammar.Row]bool{}
	for _, r := range rows {
		if seen[r] {
			return r.Rule + "\t" + r.Statement
		}
		seen[r] = true
	}
	return ""
}

// generate reads the grammar, by its extension, and returns its rows.
// lexerPath is an ANTLR parser grammar's lexer grammar, where it has one
// apart, and defined a bison grammar's %ifdef conditions.
func generate(grammarPath, lexerPath, tokensPath string, defined []string) (*grammar.Grammar, []grammar.Row, []string, error) {
	tokens, err := grammar.ReadTokens(tokensPath)
	if err != nil {
		return nil, nil, nil, err
	}
	src, err := os.ReadFile(grammarPath)
	if err != nil {
		return nil, nil, nil, err
	}
	var g *grammar.Grammar
	if strings.HasSuffix(grammarPath, ".g4") {
		if len(defined) > 0 {
			return nil, nil, nil, fmt.Errorf("%s: Defined names %%ifdef conditions, which only a bison grammar has", grammarPath)
		}
		if lexerPath != "" {
			// Parser rules first: the first of them is the start symbol.
			lexer, err := os.ReadFile(lexerPath)
			if err != nil {
				return nil, nil, nil, err
			}
			src = append(append(src, '\n'), lexer...)
		}
		g, err = grammar.ReadANTLR(string(src), tokens)
	} else if lexerPath != "" {
		return nil, nil, nil, fmt.Errorf("%s: Lexer names an ANTLR lexer grammar, and %s is not an ANTLR grammar", lexerPath, grammarPath)
	} else {
		g, err = grammar.ReadBison(string(src), tokens, defined...)
	}
	if err != nil {
		return nil, nil, nil, err
	}
	rows, uncovered := g.Rows()
	return g, rows, uncovered, nil
}

// recognized reports whether a source's judge is a recognizer over the
// grammar rather than a server.
func recognized(source string) bool { return source == SourceGrammar || source == SourceDocs }

// recognizer returns the judge of a grammar or docs suite. A statement the
// grammar derives is accepted. One it does not is rejected by a grammar,
// and undocumented by docs, which say what is valid and not what is not.
// A generated alternative the grammar does not derive has no verdict: the
// recognizer is reading the grammar otherwise than the generator. The
// suite's Overrides, where it has them, correct it (see overridden).
func recognizer(g *grammar.Grammar, source string) recognizeFunc {
	rec := g.Recognizer()
	return func(r Row) (string, string, error) {
		if rec.Accepts(r.Statement) {
			return Accept, source, nil
		}
		if r.generatedAlternative() {
			return "", "", fmt.Errorf("the recognizer does not derive the grammar's own statement")
		}
		if source == SourceDocs {
			return Undocumented, source, nil
		}
		return Reject, source, nil
	}
}

// A recognizeFunc is a recognizer's answer on one row: the verdict, and the
// source that gave it, which is the suite's unless an override names another.
type recognizeFunc func(Row) (verdict, source string, err error)

// merge returns the file's rows with its generated rows replaced by
// generated, in generated's order, followed by the hand-added rows in their
// order. A row the file already holds keeps its verdicts; a new one is
// unjudged. added and removed are the generated rows that differ.
func merge(rows []Row, generated []grammar.Row) (merged []Row, added, removed []Row) {
	old := map[rowKey]Row{}
	var hand []Row
	for _, r := range rows {
		if r.hand() {
			hand = append(hand, r)
		} else {
			old[r.key()] = r
		}
	}
	for _, g := range generated {
		r := Row{Omni: Unjudged, Expected: Unjudged, Source: noSource, Rule: g.Rule, Statement: g.Statement}
		if o, ok := old[r.key()]; ok {
			r = o
			delete(old, r.key())
		} else {
			added = append(added, r)
		}
		merged = append(merged, r)
	}
	for _, r := range rows {
		if _, gone := old[r.key()]; gone {
			removed = append(removed, r)
		}
	}
	return append(merged, hand...), added, removed
}

// sample names a few of the rows merge added and removed.
func sample(added, removed []Row) string {
	var b strings.Builder
	for i, r := range added {
		if i == 3 {
			break
		}
		fmt.Fprintf(&b, "\n  + %s\t%s", r.Rule, r.Statement)
	}
	for i, r := range removed {
		if i == 3 {
			break
		}
		fmt.Fprintf(&b, "\n  - %s\t%s", r.Rule, r.Statement)
	}
	return b.String()
}

// server returns s.Judge's function. With Parallel set, it has already asked
// about the rows todo picks, and answers for them from what it was told.
func (s Suite) server(t testing.TB, pin enginetest.Pin, rows []Row, todo func(Row) bool) func(sql string) (string, error) {
	t.Helper()
	server := s.Judge(t, pin)
	if s.Parallel <= 1 {
		return server
	}
	type answer struct {
		verdict string
		err     error
	}
	var (
		mu         sync.Mutex
		answers    = map[string]answer{}
		unanswered int
		group      sync.WaitGroup
		statements = make(chan string)
	)
	for range s.Parallel {
		group.Go(func() {
			for sql := range statements {
				v, err := server(sql)
				mu.Lock()
				answers[sql] = answer{v, err}
				if err != nil {
					unanswered++
				}
				if len(answers)%1000 == 0 {
					fmt.Fprintf(os.Stderr, "compat: %s: asked about %d statements\n", s.Path, len(answers))
				}
				mu.Unlock()
			}
		})
	}
	sent := map[string]bool{}
	for _, r := range rows {
		mu.Lock()
		stop := unanswered >= maxUnanswered
		mu.Unlock()
		if stop {
			break
		}
		if todo(r) && !sent[r.Statement] {
			sent[r.Statement] = true
			statements <- r.Statement
		}
	}
	close(statements)
	group.Wait()
	return func(sql string) (string, error) {
		a, ok := answers[sql]
		if !ok {
			return "", errors.New("not asked: the judge had stopped answering")
		}
		return a.verdict, a.err
	}
}

// judge asks the judge about every unjudged row and fills in omni's cell
// where that is unjudged too. It returns how many rows it filled. A row the
// judge gave no verdict for stays unjudged, so a partial recording is safe
// to write and a rerun resumes it. recognize, when set, is the judge.
func judge(t testing.TB, s Suite, pin enginetest.Pin, rows []Row, recognize recognizeFunc) (int, error) {
	t.Helper()
	ask := recognize
	filled, judged := 0, 0
	var unanswered []string
	todo := 0
	for _, r := range rows {
		if r.Expected == Unjudged {
			todo++
		}
	}
	for i := range rows {
		r := &rows[i]
		if r.Omni == Unjudged {
			r.Omni = s.Omni(r.Statement)
			filled++
		}
		if r.Expected != Unjudged || len(unanswered) >= maxUnanswered {
			continue
		}
		if ask == nil {
			if s.Judge == nil {
				return filled, fmt.Errorf("%s has %d unjudged rows and the suite has no judge", s.Path, todo)
			}
			server := s.server(t, pin, rows[i:], func(r Row) bool { return r.Expected == Unjudged })
			ask = func(r Row) (string, string, error) {
				v, err := server(r.Statement)
				return v, s.Source, err
			}
		}
		v, source, err := ask(*r)
		if err == nil {
			err = validVerdict(v)
		}
		if err == nil && (v == Unjudged || v == Undocumented && source != SourceDocs) {
			err = fmt.Errorf("the judge answered %q", v)
		}
		if err != nil {
			unanswered = append(unanswered, fmt.Sprintf("%s %q: %v", r.Rule, r.Statement, err))
			continue
		}
		r.Expected, r.Source = v, source
		filled++
		if judged++; judged%1000 == 0 {
			fmt.Fprintf(os.Stderr, "compat: %s: judged %d of %d rows\n", s.Path, judged, todo)
		}
	}
	if len(unanswered) > 0 {
		return filled, fmt.Errorf("the judge gave no verdict for %d statements (stopping at %d); they stay unjudged:\n  %s",
			len(unanswered), maxUnanswered, strings.Join(unanswered, "\n  "))
	}
	return filled, nil
}

// verifyJudge asks s.Judge about every judged row and collects any difference
// from the committed expected cell (or source), without modifying rows.
func verifyJudge(t testing.TB, s Suite, pin enginetest.Pin, rows []Row) ([]string, error) {
	t.Helper()
	todo := 0
	for _, r := range rows {
		if r.Expected != Unjudged {
			todo++
		}
	}
	if todo == 0 {
		return nil, nil
	}
	if s.Judge == nil {
		return nil, fmt.Errorf("%s has %d rows to verify and the suite has no judge", s.Path, todo)
	}
	server := s.server(t, pin, rows, func(r Row) bool { return r.Expected != Unjudged })
	var mismatched, unanswered []string
	checked := 0
	for _, r := range rows {
		if r.Expected == Unjudged || len(unanswered) >= maxUnanswered {
			continue
		}
		v, err := server(r.Statement)
		if err == nil {
			err = validVerdict(v)
		}
		if err == nil && (v == Unjudged || v == Undocumented && s.Source != SourceDocs) {
			err = fmt.Errorf("the judge answered %q", v)
		}
		if err != nil {
			unanswered = append(unanswered, fmt.Sprintf("%s %q: %v", r.Rule, r.Statement, err))
			continue
		}
		if v != r.Expected || s.Source != r.Source {
			mismatched = append(mismatched, fmt.Sprintf("%s: the %s judge now says %s, the row records %s (%s):\n    %s\n",
				describeRule(s.Path, r), s.Source, v, r.Expected, r.Source, r.Statement))
		}
		if checked++; checked%1000 == 0 {
			fmt.Fprintf(os.Stderr, "compat: %s: verified %d of %d rows\n", s.Path, checked, todo)
		}
	}
	if len(unanswered) > 0 {
		return mismatched, fmt.Errorf("the judge gave no verdict for %d statements (stopping at %d):\n  %s",
			len(unanswered), maxUnanswered, strings.Join(unanswered, "\n  "))
	}
	return mismatched, nil
}

// describeRule names a row by where it is and its rule.
func describeRule(path string, r Row) string {
	if r.line > 0 {
		return fmt.Sprintf("%s:%d: %s", path, r.line, r.Rule)
	}
	return fmt.Sprintf("%s: %s", path, r.Rule)
}

// describe renders one row and omni's verdict on it now.
func describe(path string, r Row, now string) string {
	where := path
	if r.line > 0 {
		where = fmt.Sprintf("%s:%d", path, r.line)
	}
	if r.Expected == Unjudged {
		return fmt.Sprintf("%s: %s: omni now says %s, and no judge has answered:\n    %s\n", where, r.Rule, now, r.Statement)
	}
	return fmt.Sprintf("%s: %s: omni now says %s, %s says %s:\n    %s\n", where, r.Rule, now, r.Source, r.Expected, r.Statement)
}

// report fails t with up to maxReported of rows, under what.
func report(t testing.TB, what string, rows []string) {
	t.Helper()
	if len(rows) == 0 {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d rows: %s\n", len(rows), what)
	for i, r := range rows {
		if i == maxReported {
			fmt.Fprintf(&b, "... and %d more\n", len(rows)-maxReported)
			break
		}
		b.WriteString(r)
	}
	t.Errorf("%s", b.String())
}

// tally counts each kind of row by how omni and the judge answer it.
type tally struct {
	kinds  []string
	byKind map[string]*counts
}

type counts struct {
	rows, agree, judgeOnly, omniOnly, other, undocumented, unjudged int
}

func (c *tally) add(r Row, now string) {
	if c.byKind == nil {
		c.byKind = map[string]*counts{}
	}
	k := r.kind()
	n, ok := c.byKind[k]
	if !ok {
		n = &counts{}
		c.byKind[k] = n
		c.kinds = append(c.kinds, k)
	}
	n.rows++
	switch {
	case r.Expected == Unjudged:
		n.unjudged++
	case r.Expected == Undocumented:
		n.undocumented++
	case now == r.Expected:
		n.agree++
	case accepts(r.Expected) && rejects(now):
		n.judgeOnly++
	case rejects(r.Expected) && accepts(now):
		n.omniOnly++
	default:
		n.other++
	}
}

// log prints the counts in one block, so a run answers how far the engine
// is from fully compatible without anything else being read.
func (c *tally) log(t testing.TB, path, pin string) {
	t.Helper()
	slices.Sort(c.kinds)
	var b strings.Builder
	fmt.Fprintf(&b, "%s at pin %s\n", path, pin)
	fmt.Fprintf(&b, "  %-28s %7s %7s %12s %10s %6s %12s %9s\n", "rows", "total", "agree", "judge only", "omni only", "other", "undocumented", "unjudged")
	var sum counts
	line := func(k string, n counts) string {
		return fmt.Sprintf("  %-28s %7d %7d %12d %10d %6d %12d %9d", k, n.rows, n.agree, n.judgeOnly, n.omniOnly, n.other, n.undocumented, n.unjudged)
	}
	for _, k := range c.kinds {
		n := c.byKind[k]
		b.WriteString(line(k, *n) + "\n")
		sum.rows += n.rows
		sum.agree += n.agree
		sum.judgeOnly += n.judgeOnly
		sum.omniOnly += n.omniOnly
		sum.other += n.other
		sum.undocumented += n.undocumented
		sum.unjudged += n.unjudged
	}
	b.WriteString(line("all", sum))
	t.Logf("%s", b.String())
}
