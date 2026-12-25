package ddlcorpus

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// A fakeEngine records on fakeServers, whose schema is a set of tables and
// whose statements are "add x", "drop x", "die", "flaky" (which answers with
// how many statements the server ran) and "leak x" (an add no reset undoes).
type fakeEngine struct {
	every  int
	mu     sync.Mutex
	starts int // the servers started, restarts among them
}

type fakeServer struct {
	e      *fakeEngine
	run    Run
	rows   map[string]bool
	leaked map[string]bool
	builds int
	ran    int
	dead   bool
	open   bool
}

func (e *fakeEngine) start(run Run) *fakeServer {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.starts++
	s := &fakeServer{e: e, run: run, leaked: map[string]bool{}}
	s.build()
	return s
}

func (e *fakeEngine) Start(_ context.Context, run Run, _ int) (Server, error) {
	return e.start(run), nil
}

func (e *fakeEngine) CheckEvery() int { return e.every }

func (e *fakeEngine) Objects(*Snapshot) []FixtureObject {
	return []FixtureObject{{Kind: "database", Path: "rel"}, {Kind: "table", Path: "rel.t"}}
}

func (s *fakeServer) build() {
	s.rows = map[string]bool{"t": true}
	for l := range s.leaked {
		s.rows[l] = true
	}
	s.builds++
}

func (s *fakeServer) Reset(context.Context) error {
	if s.open {
		return errors.New("reset with a case open")
	}
	s.build()
	return nil
}

func (s *fakeServer) snapshot() *Snapshot {
	out := NewSnapshot()
	for r := range s.rows {
		_ = out.Add("tables", r, &Row{Name: r, Cols: map[string]string{}, Facts: map[string]string{"rebuilt": fmt.Sprint(s.builds)}})
	}
	return out
}

func (s *fakeServer) Facts(context.Context) (*Snapshot, error) { return s.snapshot(), nil }

func (s *fakeServer) Read(context.Context) (*Snapshot, error) { return s.snapshot(), nil }

func (s *fakeServer) Begin(context.Context, Generated) error {
	s.open = true
	return nil
}

func (s *fakeServer) End() { s.open = false }

func (s *fakeServer) Setup(_ context.Context, stmt string) error {
	var a Answer
	if err := s.do(stmt, &a); err != nil {
		return err
	}
	if a.Code != "" {
		return fmt.Errorf("error %s: %s", a.Code, a.Message)
	}
	return nil
}

func (s *fakeServer) Execute(_ context.Context, stmt string, a *Answer) error { return s.do(stmt, a) }

func (s *fakeServer) do(stmt string, a *Answer) error {
	s.ran++
	verb, name, _ := strings.Cut(stmt, " ")
	switch {
	case verb == "die":
		s.dead = true
		return errors.New("connection lost")
	case verb == "flaky":
		a.Notes = append(a.Notes, fmt.Sprintf("warning: 1 ran %d", s.ran))
	case verb == "leak":
		s.leaked[name], s.rows[name] = true, true
	case verb == "add" && s.rows[name]:
		a.Code, a.Message = "1050", name+" exists"
	case verb == "add":
		s.rows[name] = true
	case verb == "drop" && !s.rows[name]:
		a.Code, a.Message = "1051", name+" is missing"
	case verb == "drop":
		delete(s.rows, name)
	}
	return nil
}

func (s *fakeServer) Crashed() *Death {
	if !s.dead {
		return nil
	}
	return &Death{What: "got signal 11", Site: "the trace build got signal 11", File: "?"}
}

func (s *fakeServer) Restart(context.Context) (Server, error) { return s.e.start(s.run), nil }

func (s *fakeServer) Close() {}

func (s *fakeServer) Forms(_ context.Context, g Generated) ([]string, error) {
	verb, _, _ := strings.Cut(g.Statement, " ")
	return []string{"stmt: " + verb}, nil
}

func (s *fakeServer) Site(ctx context.Context, g Generated) (*Answer, []string, error) {
	for _, stmt := range g.Setup {
		if err := s.Setup(ctx, stmt); err != nil {
			return nil, nil, err
		}
	}
	a := &Answer{}
	if err := s.do(g.Statement, a); err != nil {
		return nil, nil, err
	}
	a.Site, a.File = "check", "a.cc"
	return a, []string{"main (a.cc)", "check (a.cc)"}, nil
}

// fakeCorpus is a corpus of cases written "id: setup; statement".
func fakeCorpus(cases ...string) *Corpus {
	fam := &Family{Name: "f"}
	for _, c := range cases {
		id, text, _ := strings.Cut(c, ": ")
		setup, stmt, ok := strings.Cut(text, "; ")
		if !ok {
			setup, stmt = "", text
		}
		fam.Cases = append(fam.Cases, Case{ID: id, Setup: setup, Statement: stmt})
	}
	return &Corpus{Families: []*Family{fam}, Dialect: func(Target) *Dialect {
		return &Dialect{Kinds: []Kind{{Name: "database"}, {Name: "table", Holder: InContainer, HasParts: true}}, Container: "database"}
	}}
}

var fakeTarget = Target{Release: MustVersion("1.0")}

// TestRecord: each case's answer is what its statement did to the fixture,
// whatever the case before it left, with the site and forms the trace run
// read, and a case that kills the server answers a crash and goes on on
// another.
func TestRecord(t *testing.T) {
	c := fakeCorpus("a.add: add x", "b.taken: add t", "c.setup: add y; drop t", "d.setup.taken: add z; add z", "e.die: die now", "f.after: drop t")
	e := &fakeEngine{every: 2}
	rec, err := Record(context.Background(), c, fakeTarget, e, Options{Trace: true, Log: t.Logf})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Problems) > 0 {
		t.Errorf("problems: %q", rec.Problems)
	}
	if rec.Baseline != "tables  t\n" {
		t.Errorf("baseline %q", rec.Baseline)
	}
	for id, want := range map[string]string{
		"a.add":   "   add x\nresult: ok\nchanges: 1 rows\n+ tables  x\n",
		"b.taken": "   add t\nresult: ERROR 1050\nsite: check (a.cc)\nmessage: t exists\nchanges: none\n",
		// What the setup left is where the statement's changes start.
		"c.setup":       "   setup: add y\n   drop t\nresult: ok\nchanges: 1 rows\n- tables  t\n",
		"d.setup.taken": "   setup: add z\n   add z\nresult: ERROR 1050\nsite: check (a.cc)\nmessage: z exists\nchanges: none\n",
		"e.die":         "   die now\nresult: crash\nmessage: got signal 11\nchanges: none\n",
		"f.after":       "   drop t\nresult: ok\nchanges: 1 rows\n- tables  t\n",
	} {
		if got := rec.Answers[id].Text(); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", id, got, want)
		}
	}
	if got, want := rec.Answers["c.setup"].SetupText(), "changes: 1 rows\n+ tables  y\n"; got != want {
		t.Errorf("the setup of c.setup: %q, want %q", got, want)
	}
	// A server for each run, and another for each that e.die killed.
	if e.starts != 5 {
		t.Errorf("%d servers started, want 5", e.starts)
	}
	if got := rec.Forms["b.taken"]; !slices.Equal(got, []string{"stmt: add"}) {
		t.Errorf("forms of b.taken: %q", got)
	}
	if got := rec.Stacks["b.taken"]; !slices.Equal(got, []string{"main (a.cc)", "check (a.cc)"}) {
		t.Errorf("stack of b.taken: %q", got)
	}
}

// TestRecordProblems: two runs that answer otherwise, and a setup the
// server refuses, are the recording's problems, which the other cases do not
// stop for; a fixture a reset leaves otherwise fails the recording.
func TestRecordProblems(t *testing.T) {
	rec, err := Record(context.Background(), fakeCorpus("a: flaky", "b: add x", "c: add t; add w"), fakeTarget, &fakeEngine{every: 5}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Problems) != 2 || !strings.Contains(rec.Problems[0], `c: setup "add t": error 1050: t exists`) || !strings.Contains(rec.Problems[1], "a: the two runs answered otherwise") {
		t.Errorf("problems: %q", rec.Problems)
	}
	if got, want := rec.Answers["b"].Text(), "   add x\nresult: ok\nchanges: 1 rows\n+ tables  x\n"; got != want {
		t.Errorf("b: %q, want %q", got, want)
	}

	_, err = Record(context.Background(), fakeCorpus("a: leak x", "b: add y", "c: add z"), fakeTarget, &fakeEngine{every: 2}, Options{})
	if err == nil || !strings.Contains(err.Error(), "the reset left the fixture otherwise") {
		t.Errorf("a leak: %v", err)
	}
}
