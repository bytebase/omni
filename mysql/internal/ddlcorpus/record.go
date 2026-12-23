package ddlcorpus

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
	"github.com/bytebase/omni/mysql/parser"
)

// Options are how a recording runs.
type Options struct {
	// Workers is how many servers each of the two release runs and the
	// debug run use, each running one case at a time.
	Workers int
	// DebugPackage is the path of the package that holds the release's
	// debug build, or "" when its image holds the build.
	DebugPackage string
	// NoDebug says the release has no debug build: the third run does not
	// run, and the answers name no sites.
	NoDebug bool
	// Sweep runs the first run only: the answers, with no check and no
	// sites, for a trial that surveys releases.
	Sweep bool
	// LogDir is a host directory the debug servers write their error logs
	// and traces under, a directory each.
	LogDir string
	// Only, when set, keeps the cases whose ids it accepts: a trial.
	Only func(id string) bool
	Log  func(format string, args ...any)
}

// A Recording is what one target answered.
type Recording struct {
	Target   ddlcorpus.Target
	Pin      enginetest.Pin
	Baseline string
	Objects  *Objects
	Cases    []Generated
	Answers  map[string]*ddlcorpus.Answer
	// Stacks are the debug build's stack at each refusal, outermost first.
	Stacks map[string][]string
	// Forms are the grammar rules each case's statement reduced.
	Forms map[string][]string
	// Problems are where the recording does not hold: the two runs
	// answered a case otherwise, the debug build answered otherwise, or it
	// named no site.
	Problems []string
	// Took is how long each case took on the release build.
	Took map[string]time.Duration
}

const (
	firstRun = iota
	secondRun
	debugRun
)

// Record records a target in three runs, each on servers of its own that
// start empty and build the fixture again before each case (the first
// alone in a sweep, and no third for a release without a debug build):
//
//   - the answers: every case, in order, on the release build;
//   - the check: every case, in reverse order, on other servers of the
//     release build, whose answers must be the first run's;
//   - the sites and forms: on the debug build, every case's statement
//     prepared, which parses it and runs nothing, for the grammar rules it
//     reduces; and every case the first run refused run again, for the
//     function that refused it, with a result that must be the first
//     run's.
//
// The debug build reads INFORMATION_SCHEMA ten times slower than the
// release build, so it reads no schema but the fixture's, once, and builds
// the fixture again only after a case that changed it.
func Record(ctx context.Context, c *Corpus, pin enginetest.Pin, t ddlcorpus.Target, opts Options) (*Recording, error) {
	lctn, err := LowerCaseTableNames(t.Profile)
	if err != nil {
		return nil, err
	}
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	// The driver logs every connection a starting server drops.
	_ = gomysql.SetLogger(log.New(io.Discard, "", 0))
	type started struct {
		run int
		w   *worker
		err error
	}
	wanted := []int{firstRun}
	if !opts.Sweep {
		wanted = append(wanted, secondRun)
		if !opts.NoDebug {
			wanted = append(wanted, debugRun)
		}
	}
	n := len(wanted) * opts.Workers
	ch := make(chan started, n)
	for i := 0; i < n; i++ {
		run := wanted[i/opts.Workers]
		go func() {
			// Every server logs to the host, which tells a crash.
			o := testcontainer.FreshOptions{LowerCaseTableNames: lctn}
			o.LogDir = filepath.Join(opts.LogDir, fmt.Sprintf("%s-%s-%d", t.Release, t.Profile, i))
			_ = os.RemoveAll(o.LogDir)
			if run == debugRun {
				o.Debug, o.DebugPackage = true, opts.DebugPackage
			}
			srv, err := testcontainer.StartFresh(ctx, pin, o)
			if err != nil {
				ch <- started{err: err}
				return
			}
			w, err := newWorker(ctx, srv, o, c, t.Release, run == debugRun)
			if err != nil {
				srv.Terminate()
			}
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
				w.close()
			}
		}
	}()
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s: %w", t, errors.Join(errs...))
	}
	opts.Log("%s: %d servers for each of %d runs answer", t, opts.Workers, len(wanted))

	rec := &Recording{Target: t, Pin: pin, Answers: map[string]*ddlcorpus.Answer{}, Stacks: map[string][]string{},
		Forms: map[string][]string{}, Took: map[string]time.Duration{}}
	ref := runs[firstRun][0].baseline
	if rec.Baseline, err = ddlcorpus.Baseline(ref); err != nil {
		return nil, err
	}
	for _, ws := range runs {
		for _, w := range ws {
			if delta, err := ddlcorpus.Differences(ref, w.baseline); err != nil || len(delta) > 0 {
				return nil, fmt.Errorf("%s: two servers built the fixture otherwise (%v):\n%s", t, err, strings.Join(delta, ""))
			}
		}
	}
	rec.Objects = objectsOf(ref)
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
	answers := make([][]*ddlcorpus.Answer, 2)
	took := make([]time.Duration, len(rec.Cases))
	forms := make([][]string, len(rec.Cases))
	var runErrs [3]error
	var caseErrs [3][]error
	var all sync.WaitGroup
	for r := firstRun; r <= secondRun; r++ {
		if len(runs[r]) == 0 {
			continue
		}
		all.Add(1)
		order := forward
		if r == secondRun {
			order = backward
		}
		answers[r] = make([]*ddlcorpus.Answer, len(rec.Cases))
		go func() {
			defer all.Done()
			caseErrs[r], runErrs[r] = each(runs[r], order, func(w **worker, i int) error {
				g := rec.Cases[i]
				start := time.Now()
				a, err := (*w).run(ctx, g)
				if r == firstRun {
					took[i] = time.Since(start)
				}
				if _, ok := errors.AsType[caseError](err); ok {
					answers[r][i] = &ddlcorpus.Answer{Setup: g.Setup, Statement: g.Statement, Code: setupFailed, Message: err.Error()}
					return fmt.Errorf("%s: %w", g.ID, err)
				}
				if err != nil {
					cr := (*w).crashed()
					if cr == nil {
						return fmt.Errorf("%s: %w", g.ID, err)
					}
					// Some releases die on a case: 8.0.28 to 8.0.32
					// on a virtual column whose default names itself.
					opts.Log("%s: %s: the server crashed: %s", t, g.ID, cr.what)
					a = &ddlcorpus.Answer{Setup: g.Setup, Statement: g.Statement, Code: ddlcorpus.Crash, Message: cr.what}
					nw, err := (*w).restart(ctx)
					if err != nil {
						return fmt.Errorf("%s: start another server after a crash: %w", g.ID, err)
					}
					*w = nw
				}
				answers[r][i] = a
				return nil
			})
		}()
	}
	if len(runs[debugRun]) > 0 {
		all.Add(1)
		go func() {
			defer all.Done()
			caseErrs[debugRun], runErrs[debugRun] = each(runs[debugRun], forward, func(w **worker, i int) (err error) {
				forms[i], err = (*w).forms(ctx, rec.Cases[i])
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
		a := answers[firstRun][i]
		if answers[secondRun] != nil {
			if at, bt := a.Text(), answers[secondRun][i].Text(); at != bt {
				rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the two runs answered otherwise:\n%s", t, g.ID, ddlcorpus.LineDiff(at, bt)))
			}
		}
		rec.Answers[g.ID] = a
		rec.Took[g.ID] = took[i]
		rec.Forms[g.ID] = forms[i]
	}

	// The sites: each debug server runs a contiguous share of the refused
	// cases, in order, so that it knows when the case before changed the
	// fixture.
	var refused []int
	for i, g := range rec.Cases {
		if a := rec.Answers[g.ID]; !a.OK() && a.Code != ddlcorpus.Crash && a.Code != setupFailed && len(runs[debugRun]) > 0 {
			refused = append(refused, i)
		}
	}
	type site struct {
		a     *ddlcorpus.Answer
		trace []raised
		crash *crash // the debug build died running the case
	}
	sites := make([]site, len(rec.Cases))
	debugs := runs[debugRun]
	siteErrs := make([]error, len(debugs))
	share := 0
	if len(debugs) > 0 {
		share = (len(refused) + len(debugs) - 1) / len(debugs)
	}
	var wg sync.WaitGroup
	for k, w := range debugs {
		lo, hi := min(k*share, len(refused)), min((k+1)*share, len(refused))
		wg.Add(1)
		go func() {
			defer wg.Done()
			dirty := false
			for _, i := range refused[lo:hi] {
				g := rec.Cases[i]
				a, trace, err := w.site(ctx, g, dirty)
				if err != nil {
					cr := w.crashed()
					if cr == nil {
						siteErrs[k] = fmt.Errorf("%s on the debug build: %w", g.ID, err)
						return
					}
					opts.Log("%s: %s: the debug build crashed: %s", t, g.ID, cr)
					sites[i] = site{crash: cr}
					nw, err := w.restart(ctx)
					if err != nil {
						siteErrs[k] = fmt.Errorf("%s: start another debug server after a crash: %w", g.ID, err)
						return
					}
					w, debugs[k] = nw, nw
					dirty = false
					continue
				}
				sites[i] = site{a: a, trace: trace}
				dirty = len(g.Setup) > 0 || len(rec.Answers[g.ID].Changes) > 0
			}
		}()
	}
	wg.Wait()
	if err := errors.Join(siteErrs...); err != nil {
		return nil, fmt.Errorf("%s: %w", t, err)
	}
	for _, i := range refused {
		g := rec.Cases[i]
		a, s := rec.Answers[g.ID], sites[i]
		if s.crash != nil {
			a.Site, a.File = s.crash.site(), s.crash.file
			continue
		}
		if rt, dt := resultText(a), resultText(s.a); rt != dt {
			rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the debug build answered otherwise:\n%s", t, g.ID, ddlcorpus.LineDiff(rt, dt)))
		}
		code, _ := strconv.Atoi(a.Code)
		fn, file, stack, ok := siteOf(s.trace, code)
		if !ok {
			rec.Problems = append(rec.Problems, fmt.Sprintf("%s: %s: the debug build's trace raises no error %s", t, g.ID, a.Code))
			fn = "?"
		}
		a.Site, a.File = fn, file
		rec.Stacks[g.ID] = stack
	}
	for r, ws := range runs {
		total := map[string]time.Duration{}
		for _, w := range ws {
			for p, d := range w.phases {
				total[p] += d
			}
		}
		var parts []string
		for _, p := range []string{"rebuild", "readout", "statement", "forms", "site"} {
			if d, ok := total[p]; ok {
				parts = append(parts, fmt.Sprintf("%s %s", p, d.Round(time.Millisecond)))
			}
		}
		opts.Log("%s: run %d spent %s", t, r+1, strings.Join(parts, ", "))
	}
	return rec, nil
}

// each runs fn on every case of order, each worker running one at a time.
// fn may replace the worker it is given, as after a crash. A caseError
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
				if _, ok := errors.AsType[caseError](err); ok {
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

// A caseError fails one case and leaves its server fit for the next: a
// setup statement the server refused. A recording runs every case before it
// fails on one.
type caseError struct{ error }

// setupFailed is the Code of a case's answer when its setup failed, which
// a recording reports as a problem and writes no answer for.
const setupFailed = "setup failed"

func (e caseError) Unwrap() error { return e.error }

// resultText is what the debug build's answer must share with the release
// build's: the result, the message and the warnings.
func resultText(a *ddlcorpus.Answer) string {
	b := ddlcorpus.Answer{Code: a.Code, Message: a.Message, Lines: a.Lines, Notes: a.Notes}
	return b.Text()
}

// A worker runs cases on one server, one at a time.
type worker struct {
	srv      *testcontainer.Fresh
	pin      enginetest.Pin
	opts     testcontainer.FreshOptions
	corpus   *Corpus
	db       *sql.DB
	fixture  string
	release  ddlcorpus.Version
	debug    bool
	baseline *ddlcorpus.Snapshot
	phases   map[string]time.Duration // how long each phase of the cases took, in all
	rebuilt  int                      // how many times run rebuilt the fixture
}

// checkEvery is how often a worker reads the fixture it rebuilt back and
// holds it to the baseline: its first case and every so many after. A leak
// between two checks still shows, as the reversed second run answering
// otherwise.
const checkEvery = 20

// timed runs a phase of a case and adds its time to the worker's.
func (w *worker) timed(phase string, fn func() error) error {
	start := time.Now()
	err := fn()
	w.phases[phase] += time.Since(start)
	return err
}

func newWorker(ctx context.Context, srv *testcontainer.Fresh, o testcontainer.FreshOptions, c *Corpus, release ddlcorpus.Version, debug bool) (*worker, error) {
	db, err := srv.Open("")
	if err != nil {
		return nil, err
	}
	w := &worker{srv: srv, pin: srv.Pin, opts: o, corpus: c, db: db, fixture: c.FixtureScript(release), release: release, debug: debug, phases: map[string]time.Duration{}}
	if err := w.rebuild(ctx); err != nil {
		w.close()
		return nil, fmt.Errorf("build the fixture: %w", err)
	}
	if w.baseline, err = w.read(ctx); err != nil {
		w.close()
		return nil, fmt.Errorf("read the baseline: %w", err)
	}
	return w, nil
}

func (w *worker) close() {
	_ = w.db.Close()
	w.srv.Terminate()
}

// read reads the server's schema on a session of its own, set up by
// readoutSession: what a session caches must not carry one case's objects
// into another's readout (5.7 keeps a stored routine it parsed for
// INFORMATION_SCHEMA.PARAMETERS past the DROP DATABASE that dropped it).
func (w *worker) read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	return w.readout(ctx, false)
}

func (w *worker) readout(ctx context.Context, factsOnly bool) (*ddlcorpus.Snapshot, error) {
	conn, end, err := w.session(ctx)
	if err != nil {
		return nil, err
	}
	defer end()
	if _, err := conn.ExecContext(ctx, readoutSession(w.release)); err != nil {
		return nil, err
	}
	return readout(ctx, conn, w.release, factsOnly)
}

// rebuiltAs is the fixture as a rebuild left it, which equals the baseline
// but for the facts a rebuild changes (each table's id): the baseline's
// rows with those relations read again.
func (w *worker) rebuiltAs(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	facts, err := w.readout(ctx, true)
	if err != nil {
		return nil, err
	}
	s := ddlcorpus.NewSnapshot()
	for rel, rows := range w.baseline.Rows {
		s.Rows[rel] = rows
	}
	for rel, rows := range facts.Rows {
		s.Rows[rel] = rows
	}
	return s, nil
}

// session is a session of its own, closed by end: a case's settings and
// locks die with it.
func (w *worker) session(ctx context.Context) (*sql.Conn, func(), error) {
	conn, err := w.db.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	return conn, func() {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		_ = conn.Close()
	}, nil
}

// readOnlySchemas are the releases with read-only databases.
var readOnlySchemas = mustRange("8.0.22+")

// rebuild drops every database a user made and builds the fixture again,
// in a session with the server's settings.
func (w *worker) rebuild(ctx context.Context) error {
	// A read-only database (8.0.22+) refuses to be dropped until it is
	// writable again.
	query := "SELECT SCHEMA_NAME, '' FROM information_schema.SCHEMATA WHERE SCHEMA_NAME " + userSchema
	if readOnlySchemas.Has(w.release) {
		query = "SELECT s.SCHEMA_NAME, IFNULL(e.OPTIONS, '') FROM information_schema.SCHEMATA s " +
			"LEFT JOIN information_schema.SCHEMATA_EXTENSIONS e USING (SCHEMA_NAME) WHERE s.SCHEMA_NAME " + userSchema
	}
	conn, end, err := w.session(ctx)
	if err != nil {
		return err
	}
	defer end()
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	var dbs, readOnly []string
	for rows.Next() {
		var s, opts string
		if err := rows.Scan(&s, &opts); err != nil {
			rows.Close()
			return err
		}
		dbs = append(dbs, s)
		if strings.Contains(opts, "READ ONLY=1") {
			readOnly = append(readOnly, s)
		}
	}
	rows.Close()
	// A foreign key from one database to another holds its parent's
	// database from being dropped first.
	if _, err := conn.ExecContext(ctx, "SET SESSION foreign_key_checks = 0"); err != nil {
		return err
	}
	for _, d := range readOnly {
		if _, err := conn.ExecContext(ctx, "ALTER DATABASE "+quote(d)+" READ ONLY = 0"); err != nil {
			return err
		}
	}
	for _, d := range dbs {
		if _, err := conn.ExecContext(ctx, "DROP DATABASE "+quote(d)); err != nil {
			return err
		}
	}
	if _, err := conn.ExecContext(ctx, "SET SESSION foreign_key_checks = DEFAULT"); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, w.fixture)
	return err
}

// run runs one case on a fixture built again for it, and reads what it
// changed.
func (w *worker) run(ctx context.Context, g Generated) (*ddlcorpus.Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := w.timed("rebuild", func() error { return w.rebuild(ctx) }); err != nil {
		return nil, fmt.Errorf("rebuild the fixture: %w", err)
	}
	var before *ddlcorpus.Snapshot
	if w.rebuilt%checkEvery == 0 {
		if err := w.timed("readout", func() (err error) { before, err = w.read(ctx); return }); err != nil {
			return nil, err
		}
		if delta, err := ddlcorpus.Differences(w.baseline, before); err != nil || len(delta) > 0 {
			return nil, fmt.Errorf("the fixture rebuilt otherwise (%v):\n%s", err, strings.Join(delta, ""))
		}
	} else if err := w.timed("readout", func() (err error) { before, err = w.rebuiltAs(ctx); return }); err != nil {
		return nil, err
	}
	w.rebuilt++
	conn, end, err := w.session(ctx)
	if err != nil {
		return nil, err
	}
	ended := false
	defer func() {
		if !ended {
			end()
		}
	}()
	a := &ddlcorpus.Answer{Setup: g.Setup, Statement: g.Statement}
	for _, s := range g.Setup {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			return nil, caseError{fmt.Errorf("setup %q: %w", s, err)}
		}
	}
	if len(g.Setup) > 0 {
		// What the whole setup changed, from the fixture.
		var after *ddlcorpus.Snapshot
		if err := w.timed("readout", func() (err error) { after, err = w.read(ctx); return }); err != nil {
			return nil, err
		}
		if a.SetupChanges, err = ddlcorpus.Delta(before, after); err != nil {
			return nil, err
		}
		before = after
	}
	if err := w.timed("statement", func() error { return execute(ctx, conn, w.release, g.Statement, a) }); err != nil {
		return nil, err
	}
	// The session ends before the readout, so that nothing it holds (a
	// lock, a transaction) stands in the readout's way; what it leaves
	// behind it is what the statement did.
	end()
	ended = true
	var after *ddlcorpus.Snapshot
	if err := w.timed("readout", func() (err error) { after, err = w.read(ctx); return }); err != nil {
		return nil, err
	}
	if a.Changes, err = ddlcorpus.Delta(before, after); err != nil {
		return nil, err
	}
	return a, nil
}

// tempName is the name of a table a copying ALTER TABLE builds and renames
// into place (#sql-<pid>_<connection id>, #sql-ib<id>-<n>), which an error
// or a warning may name: it differs from one session and server to the
// next, and is written as #sql-*.
var tempName = regexp.MustCompile("#sql[0-9a-z]*-[0-9a-z_-]+")

func untemp(s string) string { return tempName.ReplaceAllString(s, "#sql-*") }

// renameErrno is the end of a rename error's message (1025), the errno of
// the rename that failed. 5.7 writes the session's last handler error there,
// which a failed rename of a partition's file does not set: exchanging a
// partition named in another case gave errno 0 on one server and 137 on the
// other. Before 8.0 it is written errno: *; from 8.0 on it is the rename's
// own (138, 150).
var renameErrno = regexp.MustCompile(`^(Error on rename of .*) \(errno: -?[0-9]+ - .*\)$`)

// clean writes a message or a warning as the answers hold it: a temporary
// table's name as #sql-*, and before 8.0 a rename error's errno as *.
func clean(release ddlcorpus.Version, s string) string {
	s = untemp(s)
	if release.Compare(ddlcorpus.MustVersion("8.0")) < 0 {
		s = renameErrno.ReplaceAllString(s, "$1 (errno: *)")
	}
	return s
}

// execute runs a statement and writes its result into a: ok and the rows
// it affected, or the error; then the warnings it left.
func execute(ctx context.Context, conn *sql.Conn, release ddlcorpus.Version, stmt string, a *ddlcorpus.Answer) error {
	res, err := conn.ExecContext(ctx, stmt)
	var me *gomysql.MySQLError
	switch {
	case err == nil:
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		a.Lines = append(a.Lines, fmt.Sprintf("rows affected: %d", n))
	case errors.As(err, &me):
		a.Code = strconv.Itoa(int(me.Number))
		a.Message = clean(release, me.Message)
		a.Lines = append(a.Lines, "sqlstate: "+string(me.SQLState[:]))
	default:
		return err
	}
	a.Notes, err = warnings(ctx, conn, release, me)
	return err
}

// forms prepares a case's statement on the debug build, which parses it
// and runs nothing, and returns the grammar rules the parse reduced. Of a
// case's setup it runs what chooses how the statement is read, the SET and
// USE statements (sql_mode, the character set, the default database), and
// nothing that changes the fixture: a parse reads no object.
func (w *worker) forms(ctx context.Context, g Generated) (out []string, err error) {
	stmt := g.Statement
	err = w.timed("forms", func() error {
		conn, end, err := w.session(ctx)
		if err != nil {
			return err
		}
		defer end()
		// A setup is one string of statements; only those that set how
		// the session reads statements run here.
		for _, setup := range g.Setup {
			for _, seg := range parser.Split(setup) {
				if seg.Empty() || !readsAs(seg.Text) {
					continue
				}
				if _, err := conn.ExecContext(ctx, seg.Text); err != nil {
					return caseError{fmt.Errorf("setup %q: %w", seg.Text, err)}
				}
			}
		}
		logPath := filepath.Join(w.srv.LogDir, "error.log")
		if _, err := conn.ExecContext(ctx, "SET SESSION debug = 'd,parser_debug'"); err != nil {
			return err
		}
		from, err := fileSize(logPath)
		if err != nil {
			return err
		}
		_, perr := conn.ExecContext(ctx, "PREPARE omni_form FROM "+sqlString(stmt))
		to, err := fileSize(logPath)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "SET SESSION debug = ''"); err != nil {
			return err
		}
		if perr == nil {
			if _, err := conn.ExecContext(ctx, "DEALLOCATE PREPARE omni_form"); err != nil {
				return err
			}
		}
		log, err := readRange(logPath, from, to)
		if err != nil {
			return err
		}
		// The log holds PREPARE's own parse, then the statement's, then
		// those of the views, triggers and routines that opening its
		// tables reads.
		parses := strings.Split(log, "Starting parse\n")
		if len(parses) < 3 {
			return fmt.Errorf("the debug build logged %d parses preparing %q, want at least 2", len(parses)-1, stmt)
		}
		out = dedupe(reductions(parses[2]))
		return nil
	})
	return out, err
}

// readsAs says a setup statement sets how the session reads statements:
// a session SET or a USE.
func readsAs(stmt string) bool {
	up := strings.ToUpper(stmt)
	f := strings.Fields(up)
	if len(f) < 2 {
		return false
	}
	switch f[0] {
	case "USE":
		return true
	case "SET":
		return !strings.Contains(up, "GLOBAL") && !strings.Contains(up, "PERSIST") &&
			!strings.Contains(up, "TRANSACTION") && !strings.Contains(up, "AUTOCOMMIT")
	}
	return false
}

// site runs a refused case again on the debug build, tracing it, and
// returns its result and the errors the trace shows raised. dirty says the
// case before changed the fixture.
func (w *worker) site(ctx context.Context, g Generated, dirty bool) (*ddlcorpus.Answer, []raised, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if dirty {
		if err := w.timed("rebuild", func() error { return w.rebuild(ctx) }); err != nil {
			return nil, nil, fmt.Errorf("rebuild the fixture: %w", err)
		}
	}
	var a ddlcorpus.Answer
	var trace []raised
	err := w.timed("site", func() error {
		conn, end, err := w.session(ctx)
		if err != nil {
			return err
		}
		defer end()
		for _, s := range g.Setup {
			if _, err := conn.ExecContext(ctx, s); err != nil {
				return caseError{fmt.Errorf("setup %q: %w", s, err)}
			}
		}
		tracePath := filepath.Join(w.srv.LogDir, "case.trace")
		_ = os.Remove(tracePath)
		if _, err := conn.ExecContext(ctx, "SET SESSION debug = '"+debugSetting("/trace/case.trace")+"'"); err != nil {
			return err
		}
		if err := execute(ctx, conn, w.release, g.Statement, &a); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "SET SESSION debug = ''"); err != nil {
			return err
		}
		b, err := os.ReadFile(tracePath)
		if err != nil {
			return fmt.Errorf("read the trace: %w", err)
		}
		trace = readTrace(string(b))
		return nil
	})
	return &a, trace, err
}

// A crash is how a debug server died running a case: the assertion it
// failed, or the signal it got.
type crash struct {
	file string // the source file and line of the assertion
	what string // the assertion's expression, or the signal
}

func (c *crash) String() string { return c.site() + " (" + c.file + ")" }

// site is the crash as an answer names its site: the release build refuses
// where the debug build asserts.
func (c *crash) site() string { return crashSite + c.what }

// crashSite opens the site of a refusal the debug build died on.
const crashSite = "the debug build "

var (
	assertion = regexp.MustCompile("(?:^|/)((?:sql|storage|include|mysys|strings)/[^:]+:[0-9]+): .*Assertion `(.*)' failed")
	signal    = regexp.MustCompile("mysqld got (signal [0-9]+)")
)

// crashed reads why the server died, nil if it is up and its log says
// nothing of a crash. A dying server can still answer a ping while it
// writes its stack, and its log can lag its death, so it looks for a
// second.
func (w *worker) crashed() *crash {
	deadline := time.Now().Add(5 * time.Second)
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		if b, err := os.ReadFile(filepath.Join(w.srv.LogDir, "error.log")); err == nil {
			log := string(b)
			if m := assertion.FindAllStringSubmatch(log, -1); len(m) > 0 {
				last := m[len(m)-1]
				return &crash{file: last[1], what: "asserts " + last[2]}
			}
			if m := signal.FindAllStringSubmatch(log, -1); len(m) > 0 {
				return &crash{file: "?", what: "got " + m[len(m)-1][1]}
			}
		}
		up := w.db.PingContext(context.Background()) == nil
		if up && time.Since(start) > time.Second || time.Now().After(deadline) {
			return nil
		}
	}
}

// restart starts another server as the worker's was started, with a log
// directory of its own, and builds the fixture on it.
func (w *worker) restart(ctx context.Context) (*worker, error) {
	o := w.opts
	if o.LogDir != "" {
		o.LogDir += "+"
		_ = os.RemoveAll(o.LogDir)
	}
	w.close()
	srv, err := testcontainer.StartFresh(ctx, w.pin, o)
	if err != nil {
		return nil, err
	}
	nw, err := newWorker(ctx, srv, o, w.corpus, w.release, w.debug)
	if err != nil {
		srv.Terminate()
		return nil, err
	}
	for p, d := range w.phases {
		nw.phases[p] += d
	}
	return nw, nil
}

// sqlString writes s as a string literal under the server's sql_mode,
// which does not hold NO_BACKSLASH_ESCAPES.
func sqlString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

// warnings reads what SHOW WARNINGS lists after a statement, less the
// error the statement answered.
func warnings(ctx context.Context, conn *sql.Conn, release ddlcorpus.Version, answered *gomysql.MySQLError) ([]string, error) {
	rows, err := conn.QueryContext(ctx, "SHOW WARNINGS")
	var me *gomysql.MySQLError
	if errors.As(err, &me) {
		// A CREATE TABLE ... START TRANSACTION leaves the session taking
		// nothing but COMMIT and ROLLBACK.
		return []string{fmt.Sprintf("show warnings: ERROR %d %s", me.Number, me.Message)}, nil
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var level, msg string
		var code int
		if err := rows.Scan(&level, &code, &msg); err != nil {
			return nil, err
		}
		if answered != nil && level == "Error" && code == int(answered.Number) && msg == answered.Message {
			continue
		}
		out = append(out, fmt.Sprintf("%s: %d %s", strings.ToLower(level), code, ddlcorpus.IndentLines(clean(release, msg), "          ")))
	}
	return out, rows.Err()
}

func fileSize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

func readRange(path string, from, to int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b := make([]byte, to-from)
	if _, err := f.ReadAt(b, from); err != nil {
		return "", err
	}
	return string(b), nil
}

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}
