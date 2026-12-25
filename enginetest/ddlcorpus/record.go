package ddlcorpus

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/bytebase/omni/enginetest"
)

// An Engine is what recording a target asks of its engine.
type Engine interface {
	// Start starts a server for a run, with the fixture built. i numbers the
	// servers of the recording, from 0.
	Start(ctx context.Context, run Run, i int) (Server, error)
	// Objects lists the fixture's objects, which the cases are written
	// from, as a readout of the fixture holds them.
	Objects(baseline *Snapshot) []FixtureObject
	// CheckEvery is how often a server's fixture is read back whole after a
	// reset and held to the baseline: before its first case and every so
	// many after. A fixture a reset left otherwise fails the recording, since
	// cases ran on it since the last check; checked before each case (1),
	// none did, and another server takes the place of the one its last case
	// ruined. Between two checks a leak still shows as the second run
	// answering otherwise.
	CheckEvery() int
}

// A Run is one of a recording's runs, each on servers of its own.
type Run int

const (
	// FirstRun answers every case, in order.
	FirstRun Run = iota
	// SecondRun answers them in reverse order, and must answer alike.
	SecondRun
	// TraceRun answers nothing: its servers are FormReaders or SiteReaders,
	// such as a debug build's, slower or otherwise not what a user runs.
	TraceRun
)

// A Server is a server, or a database of one, that runs one case at a
// time. The loop calls its methods in this order for each case: Reset, Facts
// or Read, Begin, Setup for each setup statement and then Read, Execute, End,
// Read.
type Server interface {
	// Reset puts the fixture back as Start built it, whatever the case before
	// did, whether that was refused or not. How is the engine's: building the
	// fixture again, rolling a transaction back, or repairing what the case
	// changed, which the server saw run and read. It returns ErrRuined where
	// the case left a server no reset puts right, and another takes its
	// place.
	Reset(ctx context.Context) error
	// Facts reads the relations whose rows hold facts a reset changes with
	// the schema the same, as a table's id is; nil when a reset changes none.
	Facts(ctx context.Context) (*Snapshot, error)
	// Begin opens the session a case runs in, whose settings and locks end
	// with it.
	Begin(ctx context.Context, g Generated) error
	// Setup runs one of the case's setup statements.
	Setup(ctx context.Context, stmt string) error
	// Execute runs the case's statement and writes what the engine said into
	// the answer: ok or the error, and its other lines and notes. An error is
	// one the engine did not say, such as a connection lost.
	Execute(ctx context.Context, stmt string, a *Answer) error
	// End closes what Begin opened, after Execute or a refused Setup, so
	// that nothing the session holds stands in the readout's way. An engine
	// whose Reset rolls the case back keeps its transaction open for Read.
	End()
	// Read reads the schema: of the fixture, of what the setup left, with
	// the case open, and of what the statement left, with it ended.
	Read(ctx context.Context) (*Snapshot, error)
	// Crashed is why the server died by itself, as its own log tells: a
	// signal it got or an assertion that failed. It is nil when it is up, and
	// for one something killed, as the kernel does when memory runs out: that
	// says nothing of the case, and stops the recording. It is asked after an
	// error that is not the engine's, and after a Setup that failed, for
	// either.
	Crashed() *Death
	// Restart closes the server and starts another as Start did.
	Restart(ctx context.Context) (Server, error)
	Close()
}

// ErrRuined is a Server's, of a case that left it such that no reset puts
// the fixture back: MariaDB runs DROP DATABASE mysql.
var ErrRuined = errors.New("the case before ruined the server")

// A Death is how a server died running a case.
type Death struct {
	What string // the signal or the assertion, the Message of a crash's answer
	// Site and File are the site and file of an answer whose case the engine
	// refuses and the trace run's server died on.
	Site, File string
}

// A FormReader names the forms of the engine's grammar a case's statement
// takes, given its setup too, which may set how the statement is read. An
// Engine that is one reads them with no server, from a parser of the
// release's; else the trace run's servers may be, and run nothing that
// changes the fixture.
type FormReader interface {
	Forms(ctx context.Context, g Generated) ([]string, error)
}

// A SiteReader is a Server of the trace run that names where a refusal
// was raised.
type SiteReader interface {
	// Site runs a refused case again, and returns its answer, whose result,
	// message and lines must be the first run's and whose Site is "" when
	// nothing names it, and the stack it was raised on, outermost first.
	Site(ctx context.Context, g Generated) (a *Answer, stack []string, err error)
}

// Options are how a recording runs.
type Options struct {
	// Workers is how many servers each run uses, each running one case at a
	// time.
	Workers int
	// Trace has a third run read sites, and forms unless the Engine does
	// (TraceRun). An engine whose Execute names the site, and that reads
	// forms with no server, needs none.
	Trace bool
	// Sweep runs the first run only: the answers, with no check and no
	// sites, for a trial that surveys releases.
	Sweep bool
	// Only, when set, keeps the cases whose ids it accepts: a trial.
	Only func(id string) bool
	Log  func(format string, args ...any)
}

// A Recording is what one target answered.
type Recording struct {
	Target   Target
	Pin      enginetest.Pin // what it ran on, which the engine's package sets
	Baseline string
	Objects  *Objects
	Cases    []Generated
	Answers  map[string]*Answer
	// Stacks are the stack of each refusal the trace run read a site for,
	// outermost first.
	Stacks map[string][]string
	// Forms are the grammar forms each case's statement took.
	Forms map[string][]string
	// Problems are where the recording does not hold: the two runs
	// answered a case otherwise, the trace run answered otherwise, or it
	// named no site.
	Problems []string
	// Took is how long each case took in the first run.
	Took map[string]time.Duration
}

const (
	caseTimeout = 2 * time.Minute // one case, from its reset to its last readout
	siteTimeout = 5 * time.Minute // one refusal's site
)

// Record records a target in three runs, each on servers of its own, with
// the fixture reset before each case (the first alone in a sweep, and the
// third only when Options.Trace asks for it):
//
//   - the answers: every case, in order;
//   - the check: every case, in reverse order, on other servers, whose
//     answers must be the first run's;
//   - the forms and sites: every case's statement, for the forms of the
//     grammar it takes; and every case the first run refused run again, for
//     where it was refused, with a result that must be the first run's.
//
// The trace run reads no schema but the fixture's, once, and resets the
// fixture only after a case that changed it.
func Record(ctx context.Context, c *Corpus, t Target, eng Engine, opts Options) (*Recording, error) {
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	type started struct {
		run Run
		w   *worker
		err error
	}
	wanted := []Run{FirstRun}
	if !opts.Sweep {
		wanted = append(wanted, SecondRun)
		if opts.Trace {
			wanted = append(wanted, TraceRun)
		}
	}
	n := len(wanted) * opts.Workers
	ch := make(chan started, n)
	for i := 0; i < n; i++ {
		run := wanted[i/opts.Workers]
		go func() {
			srv, err := eng.Start(ctx, run, i)
			if err != nil {
				ch <- started{err: err}
				return
			}
			w, err := newWorker(ctx, srv, eng.CheckEvery())
			ch <- started{run, w, err}
		}()
	}
	runs := make([][]*worker, 3)
	var errs []error
	for i := 0; i < n; i++ {
		s := <-ch
		if s.err != nil {
			errs = append(errs, s.err)
			continue
		}
		runs[s.run] = append(runs[s.run], s.w)
	}
	defer func() {
		for _, ws := range runs {
			for _, w := range ws {
				w.srv.Close()
			}
		}
	}()
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s: %w", t, errors.Join(errs...))
	}
	opts.Log("%s: %d servers for each of %d runs answer", t, opts.Workers, len(wanted))

	rec := &Recording{Target: t, Answers: map[string]*Answer{}, Stacks: map[string][]string{},
		Forms: map[string][]string{}, Took: map[string]time.Duration{}}
	ref := runs[FirstRun][0].baseline
	var err error
	if rec.Baseline, err = Baseline(ref); err != nil {
		return nil, err
	}
	for _, ws := range runs {
		for _, w := range ws {
			if delta, err := Differences(ref, w.baseline); err != nil || len(delta) > 0 {
				return nil, fmt.Errorf("%s: two servers built the fixture otherwise (%v):\n%s", t, err, strings.Join(delta, ""))
			}
		}
	}
	if rec.Objects, err = NewObjects(c.Dialect(t), eng.Objects(ref)); err != nil {
		return nil, fmt.Errorf("%s: %w", t, err)
	}
	cases, err := c.Generate(t, rec.Objects)
	if err != nil {
		return nil, err
	}
	for _, g := range cases {
		if opts.Only == nil || opts.Only(g.ID) {
			rec.Cases = append(rec.Cases, g)
		}
	}
	opts.Log("%s: %d cases", t, len(rec.Cases))

	forward := make([]int, len(rec.Cases))
	backward := make([]int, len(rec.Cases))
	for i := range forward {
		forward[i] = i
		backward[i] = len(forward) - 1 - i
	}
	answers := make([][]*Answer, 2)
	took := make([]time.Duration, len(rec.Cases))
	forms := make([][]string, len(rec.Cases))
	var runErrs [3]error
	var caseErrs [3][]error
	var all sync.WaitGroup
	for r := FirstRun; r <= SecondRun; r++ {
		if len(runs[r]) == 0 {
			continue
		}
		all.Add(1)
		order := forward
		if r == SecondRun {
			order = backward
		}
		answers[r] = make([]*Answer, len(rec.Cases))
		go func() {
			defer all.Done()
			caseErrs[r], runErrs[r] = each(runs[r], order, func(w **worker, i int) error {
				g := rec.Cases[i]
				start := time.Now()
				var a *Answer
				err := unruined(ctx, w, opts.Log, func(w *worker) (err error) { a, err = w.run(ctx, g); return })
				if r == FirstRun {
					took[i] = time.Since(start)
				}
				refused, setup := errors.AsType[SetupError](err)
				if err != nil {
					if cr := (*w).srv.Crashed(); cr != nil {
						// Some releases die on a case: MySQL 8.0.28 to 8.0.32
						// on a virtual column whose default names itself.
						opts.Log("%s: %s: the server crashed: %s", t, g.ID, cr.What)
						nw, err := (*w).restart(ctx)
						if err != nil {
							return fmt.Errorf("%s: start another server after a crash: %w", g.ID, err)
						}
						*w = nw
						a = &Answer{Setup: g.Setup, Statement: g.Statement, Code: Crash, Message: cr.What}
						refused.Err = fmt.Errorf("the server crashed: %s", cr.What)
					} else if !setup {
						return fmt.Errorf("%s: %w", g.ID, err)
					}
				}
				if setup {
					answers[r][i] = &Answer{Setup: g.Setup, Statement: g.Statement, Code: setupFailed, Message: refused.Error()}
					return fmt.Errorf("%s: %w", g.ID, refused)
				}
				answers[r][i] = a
				return nil
			})
		}()
	}
	if fr, ok := eng.(FormReader); ok && !opts.Sweep {
		all.Add(1)
		go func() {
			defer all.Done()
			for i, g := range rec.Cases {
				var err error
				if forms[i], err = fr.Forms(ctx, g); err != nil {
					runErrs[TraceRun] = fmt.Errorf("%s: read its forms: %w", g.ID, err)
					return
				}
			}
		}()
	} else if len(runs[TraceRun]) > 0 {
		all.Add(1)
		go func() {
			defer all.Done()
			caseErrs[TraceRun], runErrs[TraceRun] = each(runs[TraceRun], forward, func(w **worker, i int) error {
				fr, ok := (*w).srv.(FormReader)
				if !ok {
					return nil
				}
				err := (*w).timed("forms", func() (err error) { forms[i], err = fr.Forms(ctx, rec.Cases[i]); return })
				if err != nil {
					err = fmt.Errorf("%s: %w", rec.Cases[i].ID, err)
				}
				return err
			})
		}()
	}
	all.Wait()
	if err := errors.Join(runErrs[:]...); err != nil {
		return nil, fmt.Errorf("%s: %w", t, err)
	}
	// A case the server would not set up is a problem of the recording,
	// which then writes nothing, but the trial still reports the rest.
	seen := map[string]bool{}
	for _, errs := range caseErrs {
		for _, err := range errs {
			if p := fmt.Sprintf("%s: %v", t, err); !seen[p] {
				seen[p] = true
				rec.Problems = append(rec.Problems, p)
			}
		}
	}
	for i, g := range rec.Cases {
		a := answers[FirstRun][i]
		if answers[SecondRun] != nil {
			if at, bt := a.Text(), answers[SecondRun][i].Text(); at != bt {
				rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the two runs answered otherwise:\n%s", t, g.ID, LineDiff(at, bt)))
			}
		}
		rec.Answers[g.ID] = a
		rec.Took[g.ID] = took[i]
		rec.Forms[g.ID] = forms[i]
	}
	if err := rec.readSites(ctx, runs[TraceRun], opts.Log); err != nil {
		return nil, fmt.Errorf("%s: %w", t, err)
	}
	for r, ws := range runs {
		total := map[string]time.Duration{}
		for _, w := range ws {
			for p, d := range w.phases {
				total[p] += d
			}
		}
		var parts []string
		for _, p := range []string{"reset", "readout", "statement", "forms", "site"} {
			if d, ok := total[p]; ok {
				parts = append(parts, fmt.Sprintf("%s %s", p, d.Round(time.Millisecond)))
			}
		}
		opts.Log("%s: run %d spent %s", t, r+1, strings.Join(parts, ", "))
	}
	return rec, nil
}

// readSites names the site of each refusal: each server of the trace run
// takes a contiguous share of the refused cases, in order, so that it knows
// when the case before changed the fixture. It may replace a server of ws, as
// after a crash.
func (rec *Recording) readSites(ctx context.Context, ws []*worker, log func(string, ...any)) error {
	if len(ws) == 0 {
		return nil
	}
	if _, ok := ws[0].srv.(SiteReader); !ok {
		return nil
	}
	var refused []int
	for i, g := range rec.Cases {
		if a := rec.Answers[g.ID]; !a.OK() && a.Code != Crash && a.Code != setupFailed {
			refused = append(refused, i)
		}
	}
	type site struct {
		a     *Answer
		stack []string
		crash *Death // the server died running the case
	}
	sites := make([]site, len(rec.Cases))
	errs := make([]error, len(ws))
	share := (len(refused) + len(ws) - 1) / len(ws)
	var wg sync.WaitGroup
	for k, w := range ws {
		lo, hi := min(k*share, len(refused)), min((k+1)*share, len(refused))
		wg.Add(1)
		go func() {
			defer wg.Done()
			dirty := false
			for _, i := range refused[lo:hi] {
				g := rec.Cases[i]
				var a *Answer
				var stack []string
				err := unruined(ctx, &w, log, func(w *worker) (err error) { a, stack, err = w.site(ctx, g, dirty); return })
				ws[k] = w
				if err != nil {
					cr := w.srv.Crashed()
					if cr == nil {
						errs[k] = fmt.Errorf("%s in the trace run: %w", g.ID, err)
						return
					}
					log("%s: %s: the trace run's server crashed: %s (%s)", rec.Target, g.ID, cr.Site, cr.File)
					sites[i] = site{crash: cr}
					nw, err := w.restart(ctx)
					if err != nil {
						errs[k] = fmt.Errorf("%s: start another server of the trace run after a crash: %w", g.ID, err)
						return
					}
					w, ws[k] = nw, nw
					dirty = false
					continue
				}
				sites[i] = site{a: a, stack: stack}
				dirty = len(g.Setup) > 0 || len(rec.Answers[g.ID].Changes) > 0
			}
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for _, i := range refused {
		g := rec.Cases[i]
		a, s := rec.Answers[g.ID], sites[i]
		if s.crash != nil {
			a.Site, a.File = s.crash.Site, s.crash.File
			continue
		}
		if rt, dt := resultText(a), resultText(s.a); rt != dt {
			rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the trace run answered otherwise:\n%s", rec.Target, g.ID, LineDiff(rt, dt)))
		}
		a.Site, a.File, a.Line = s.a.Site, s.a.File, s.a.Line
		if len(a.More) == len(s.a.More) {
			a.More = s.a.More // the same errors, with their sites
		}
		if a.Site == "" {
			rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the trace run shows nothing raise error %s", rec.Target, g.ID, a.Code))
			a.Site = "?"
		}
		rec.Stacks[g.ID] = s.stack
	}
	return nil
}

// unruined runs fn on a worker and, where a reset finds that the case
// before ruined its server, once more on another that takes its place.
func unruined(ctx context.Context, w **worker, log func(string, ...any), fn func(w *worker) error) error {
	err := fn(*w)
	if !errors.Is(err, ErrRuined) {
		return err
	}
	log("another server takes the place of one: %v", err)
	nw, err := (*w).restart(ctx)
	if err != nil {
		return fmt.Errorf("start another server in a ruined one's place: %w", err)
	}
	*w = nw
	return fn(nw)
}

// each runs fn on every case of order, each worker running one at a time.
// fn may replace the worker it is given, as after a crash. A SetupError
// fails its case alone, and each returns them all; any other error stops
// its worker.
func each(workers []*worker, order []int, fn func(w **worker, i int) error) (failed []error, err error) {
	next := make(chan int)
	errs := make([]error, len(workers))
	cases := make([][]error, len(workers))
	var wg sync.WaitGroup
	for k := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				if errs[k] != nil {
					continue
				}
				err := fn(&workers[k], i)
				if _, ok := errors.AsType[SetupError](err); ok {
					cases[k] = append(cases[k], err)
					continue
				}
				errs[k] = err
			}
		}()
	}
	for _, i := range order {
		next <- i
	}
	close(next)
	wg.Wait()
	for _, c := range cases {
		failed = append(failed, c...)
	}
	return failed, errors.Join(errs...)
}

// A SetupError is a setup statement the server refused, or died on, which
// fails one case and leaves its worker a server fit for the next. A recording
// runs every case before it fails on one.
type SetupError struct {
	Stmt string
	Err  error
}

func (e SetupError) Error() string { return fmt.Sprintf("setup %q: %v", e.Stmt, e.Err) }
func (e SetupError) Unwrap() error { return e.Err }

// setupFailed is the Code of a case's answer when its setup failed, which
// a recording reports as a problem and writes no answer for.
const setupFailed = "setup failed"

// resultText is what the trace run's answer must share with the first
// run's: the errors less their sites, and the warnings.
func resultText(a *Answer) string {
	b := Answer{Code: a.Code, Message: a.Message, Lines: a.Lines, More: a.More, Ended: a.Ended, Notes: a.Notes}
	return WithoutSite(b.Text())
}

// A worker runs cases on one server, one at a time.
type worker struct {
	srv        Server
	checkEvery int
	baseline   *Snapshot
	phases     map[string]time.Duration // how long each phase of the cases took, in all
	resets     int                      // how many times run reset the fixture
}

// newWorker is a worker on a server just started; it closes the server when
// it fails.
func newWorker(ctx context.Context, srv Server, checkEvery int) (*worker, error) {
	w := &worker{srv: srv, checkEvery: checkEvery, phases: map[string]time.Duration{}}
	var err error
	if w.baseline, err = srv.Read(ctx); err != nil {
		srv.Close()
		return nil, fmt.Errorf("read the baseline: %w", err)
	}
	return w, nil
}

// restart is a worker on another server, started as w's was.
func (w *worker) restart(ctx context.Context) (*worker, error) {
	srv, err := w.srv.Restart(ctx)
	if err != nil {
		return nil, err
	}
	nw, err := newWorker(ctx, srv, w.checkEvery)
	if err != nil {
		return nil, err
	}
	for p, d := range w.phases {
		nw.phases[p] += d
	}
	return nw, nil
}

// timed runs a phase of a case and adds its time to the worker's.
func (w *worker) timed(phase string, fn func() error) error {
	start := time.Now()
	err := fn()
	w.phases[phase] += time.Since(start)
	return err
}

// read reads the schema as a phase of a case.
func (w *worker) read(ctx context.Context) (s *Snapshot, err error) {
	err = w.timed("readout", func() (err error) { s, err = w.srv.Read(ctx); return })
	return s, err
}

// reset resets the fixture and returns it as the reset left it: read back
// whole and held to the baseline every checkEvery resets, and otherwise the
// baseline with the relations that hold facts read again.
func (w *worker) reset(ctx context.Context) (*Snapshot, error) {
	if err := w.timed("reset", func() error { return w.srv.Reset(ctx) }); err != nil {
		return nil, fmt.Errorf("reset the fixture: %w", err)
	}
	if w.resets%w.checkEvery == 0 {
		s, err := w.read(ctx)
		if err != nil {
			return nil, err
		}
		if delta, err := Differences(w.baseline, s); err != nil || len(delta) > 0 {
			err := fmt.Errorf("the reset left the fixture otherwise (%v):\n%s", err, strings.Join(delta, ""))
			if w.checkEvery == 1 && w.resets > 0 {
				err = fmt.Errorf("%w: %w", ErrRuined, err)
			}
			return nil, err
		}
		w.resets++
		return s, nil
	}
	w.resets++
	var facts *Snapshot
	if err := w.timed("readout", func() (err error) { facts, err = w.srv.Facts(ctx); return }); err != nil {
		return nil, err
	}
	if facts == nil {
		return w.baseline, nil
	}
	s := NewSnapshot()
	for rel, rows := range w.baseline.Rows {
		s.Rows[rel] = rows
	}
	for rel, rows := range facts.Rows {
		s.Rows[rel] = rows
	}
	return s, nil
}

// run runs one case on a fixture reset for it, and reads what it changed.
func (w *worker) run(ctx context.Context, g Generated) (*Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, caseTimeout)
	defer cancel()
	fixture, err := w.reset(ctx)
	if err != nil {
		return nil, err
	}
	before := fixture
	if err := w.srv.Begin(ctx, g); err != nil {
		return nil, err
	}
	ended := false
	end := func() {
		if !ended {
			ended = true
			w.srv.End()
		}
	}
	defer end()
	a := &Answer{Setup: g.Setup, Statement: g.Statement}
	for _, s := range g.Setup {
		if err := w.srv.Setup(ctx, s); err != nil {
			return nil, SetupError{s, err}
		}
	}
	if len(g.Setup) > 0 {
		// What the whole setup changed, from the fixture.
		after, err := w.read(ctx)
		if err != nil {
			return nil, err
		}
		if a.SetupChanges, err = Delta(before, after); err != nil {
			return nil, err
		}
		before = after
	}
	if err := w.timed("statement", func() error { return w.srv.Execute(ctx, g.Statement, a) }); err != nil {
		return nil, err
	}
	end()
	after, err := w.read(ctx)
	if err != nil {
		return nil, err
	}
	if a.Ended {
		// The setup went with the transaction it ran in.
		before = fixture
	}
	if a.Changes, err = Delta(before, after); err != nil {
		return nil, err
	}
	return a, nil
}

// site runs a refused case again on a server of the trace run. dirty says
// the case before changed the fixture.
func (w *worker) site(ctx context.Context, g Generated, dirty bool) (a *Answer, stack []string, err error) {
	ctx, cancel := context.WithTimeout(ctx, siteTimeout)
	defer cancel()
	if dirty {
		if err := w.timed("reset", func() error { return w.srv.Reset(ctx) }); err != nil {
			return nil, nil, fmt.Errorf("reset the fixture: %w", err)
		}
	}
	err = w.timed("site", func() (err error) { a, stack, err = w.srv.(SiteReader).Site(ctx, g); return })
	return a, stack, err
}
