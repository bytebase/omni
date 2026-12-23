package ddlcorpus

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/pg/internal/testcontainer"
	"github.com/bytebase/omni/pg/parser"
)

// ServerSettings are what every recording server runs with. A throwaway
// server needs no durability, and these make a clone cost about 60 ms on
// every release where 12 to 14, which copy a database file by file with a
// checkpoint at each create and drop, would take 250 ms. autovacuum is off
// so that nothing writes the template behind the recording's back.
var ServerSettings = []string{"fsync=off", "full_page_writes=off", "synchronous_commit=off", "autovacuum=off"}

// sessionSettings are every connection's: messages in English, and values
// written the same whatever the image's defaults.
var sessionSettings = map[string]string{
	"lc_messages":        "C",
	"TimeZone":           "UTC",
	"DateStyle":          "ISO, MDY",
	"IntervalStyle":      "postgres",
	"extra_float_digits": "1",
	"statement_timeout":  "60s",
	"application_name":   "ddlcorpus",
}

// Options tune a recording.
type Options struct {
	Workers int   // cases run at once on each server, each on its own clone
	Name    Namer // names an error's site; nil writes the routine
	Log     func(format string, args ...any)
	// Match picks the cases to record by id; nil records every case. Each
	// case runs on its own clone of the fixture, so its answer depends only
	// on the fixture, its setup and its statement, and a recording of some
	// cases answers them as a recording of every case would.
	Match *regexp.Regexp
}

// A Recording is one release's answers.
type Recording struct {
	Release  int
	Pin      enginetest.Pin
	Baseline string
	Objects  *Objects
	Cases    []Generated
	Answers  map[string]*Answer
	Elapsed  time.Duration // the slower server's recording
	CaseTime time.Duration // summed over cases
	// Match is the cases the recording was asked for, nil for every case:
	// Merge keeps the answers of the others, and Unasked lists the ids of
	// those the release runs (CheckSelection).
	Match   *regexp.Regexp
	Unasked []string
}

// Record records a release twice, on two fresh servers at once: the second
// first spends 5,000 OIDs and 500 transaction IDs and runs the cases in
// reverse order. It returns the first recording when every answer agrees,
// and an error listing the lines that differ otherwise.
func Record(ctx context.Context, c *Corpus, pin enginetest.Pin, release int, opts Options) (*Recording, error) {
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	var recs [2]*Recording
	var errs [2]error
	var wg sync.WaitGroup
	for i := range recs {
		wg.Add(1)
		go func(second bool, i int) {
			defer wg.Done()
			recs[i], errs[i] = recordOnce(ctx, c, pin, release, second, opts)
		}(i == 1, i)
	}
	wg.Wait()
	if err := errors.Join(errs[0], errs[1]); err != nil {
		return nil, err
	}
	if diffs := compareRecordings(recs[0], recs[1]); len(diffs) > 0 {
		return nil, fmt.Errorf("PostgreSQL %d answered two recordings differently, in %d places; exclude what depends on the run, or write it as what it names:\n%s",
			release, len(diffs), strings.Join(diffs, "\n"))
	}
	if recs[1].Elapsed > recs[0].Elapsed {
		recs[0].Elapsed = recs[1].Elapsed
	}
	return recs[0], nil
}

func recordOnce(ctx context.Context, c *Corpus, pin enginetest.Pin, release int, second bool, opts Options) (*Recording, error) {
	start := time.Now()
	run := "first"
	if second {
		run = "second"
	}
	srv, err := testcontainer.StartFresh(ctx, pin, ServerSettings...)
	if err != nil {
		return nil, fmt.Errorf("PostgreSQL %d, %s recording: %w", release, run, err)
	}
	defer srv.Terminate()
	if srv.Major != release {
		return nil, fmt.Errorf("pin %s is PostgreSQL %d, not %d", pin.Role, srv.Major, release)
	}
	rec, err := recordOn(ctx, srv, c, release, second, opts)
	if err != nil {
		return nil, fmt.Errorf("PostgreSQL %d, %s recording: %w", release, run, err)
	}
	rec.Pin = pin
	rec.Elapsed = time.Since(start)
	opts.Log("PostgreSQL %d, %s recording: %d cases in %v (%v summed over cases, %d workers)",
		release, run, len(rec.Cases), rec.Elapsed.Round(time.Millisecond), rec.CaseTime.Round(time.Millisecond), opts.Workers)
	return rec, nil
}

// Roles creates the fixture's roles, before the fixture: fx_owner owns the
// fixture database, and owner_a and owner_b exist so that OWNER TO can run.
const Roles = "CREATE ROLE fx_owner; CREATE ROLE owner_a; CREATE ROLE owner_b"

func connect(ctx context.Context, srv *testcontainer.Fresh, database string, notices *[]*pgconn.Notice) (*pgconn.PgConn, error) {
	cfg := srv.Config(database)
	for k, v := range sessionSettings {
		cfg.RuntimeParams[k] = v
	}
	if notices != nil {
		cfg.OnNotice = func(_ *pgconn.PgConn, n *pgconn.Notice) { *notices = append(*notices, n) }
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return conn.PgConn(), nil
}

// execScript runs each statement of a script on its own, so that each
// commits before the next runs.
func execScript(ctx context.Context, pc *pgconn.PgConn, script string) error {
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		if _, err := run(ctx, pc, seg.Text); err != nil {
			return fmt.Errorf("%w\nin: %s", err, strings.TrimSpace(seg.Text))
		}
	}
	return nil
}

func recordOn(ctx context.Context, srv *testcontainer.Fresh, c *Corpus, release int, second bool, opts Options) (*Recording, error) {
	admin, err := connect(ctx, srv, "postgres", nil)
	if err != nil {
		return nil, err
	}
	defer admin.Close(ctx)
	if second {
		if err := moveCounters(ctx, admin); err != nil {
			return nil, err
		}
	}
	if _, err := run(ctx, admin, Roles); err != nil {
		return nil, fmt.Errorf("roles: %w", err)
	}
	if err := buildFixture(ctx, srv, admin, c, release, "fx"); err != nil {
		return nil, err
	}
	p, rec, err := readBaseline(ctx, srv, admin, release, "fx")
	if err != nil {
		return nil, err
	}
	if rec.Cases, err = c.Generate(release, rec.Objects); err != nil {
		return nil, err
	}
	if opts.Match != nil {
		// A release may run none of the cases asked for, as when a case's
		// releases were narrowed: Merge then drops their answers there.
		rec.Match = opts.Match
		rec.Unasked = []string{}
		rec.Cases = slices.DeleteFunc(rec.Cases, func(g Generated) bool {
			if opts.Match.MatchString(g.ID) {
				return false
			}
			rec.Unasked = append(rec.Unasked, g.ID)
			return true
		})
	}
	sharedBefore, err := sharedState(ctx, admin)
	if err != nil {
		return nil, err
	}
	order := make([]int, len(rec.Cases))
	for i := range order {
		order[i] = i
		if second {
			order[i] = len(order) - 1 - i
		}
	}
	if err := p.runCases(ctx, srv, rec, order, opts, "ddl_clone_"); err != nil {
		return nil, err
	}
	sharedAfter, err := sharedState(ctx, admin)
	if err != nil {
		return nil, err
	}
	if diff := diffShared(sharedBefore, sharedAfter); diff != "" {
		return nil, fmt.Errorf("the cases changed the shared catalogs, which no clone undoes:\n%s", diff)
	}
	return rec, nil
}

// buildFixture creates the fixture as database fx, owned by fx_owner.
func buildFixture(ctx context.Context, srv *testcontainer.Fresh, admin *pgconn.PgConn, c *Corpus, release int, fx string) error {
	if _, err := run(ctx, admin, "CREATE DATABASE "+fx+" OWNER fx_owner"); err != nil {
		return fmt.Errorf("fixture database: %w", err)
	}
	pc, err := connect(ctx, srv, fx, nil)
	if err != nil {
		return err
	}
	defer pc.Close(ctx)
	for _, f := range c.FixtureFor(release) {
		if err := execScript(ctx, pc, f.Text); err != nil {
			return fmt.Errorf("fixture %s: %w", f.Name, err)
		}
	}
	return nil
}

// A fixtureDB is a server's fixture, which every case clones, with the
// baseline read on a clone of it.
type fixtureDB struct {
	name string
	cats []*catalog
	base *snapshot
	rend *renderer
}

// readBaseline reads the baseline on a clone of the fixture, like every
// case, so that what CREATE DATABASE writes outside the copy is in it too.
func readBaseline(ctx context.Context, srv *testcontainer.Fresh, admin *pgconn.PgConn, release int, fx string) (*fixtureDB, *Recording, error) {
	rec := &Recording{Release: release, Answers: map[string]*Answer{}}
	const baseDB = "ddl_clone_base"
	// CREATE DATABASE runs alone: a query of several statements is one
	// transaction, which it refuses.
	if _, err := run(ctx, admin, "DROP DATABASE IF EXISTS "+baseDB); err != nil {
		return nil, nil, err
	}
	if _, err := run(ctx, admin, "CREATE DATABASE "+baseDB+" TEMPLATE "+fx+" OWNER fx_owner"); err != nil {
		return nil, nil, fmt.Errorf("baseline clone: %w", err)
	}
	bc, err := connect(ctx, srv, baseDB, nil)
	if err != nil {
		return nil, nil, err
	}
	cats, err := loadCatalogs(ctx, bc)
	if err != nil {
		bc.Close(ctx)
		return nil, nil, err
	}
	rd := &reader{cats: cats, db: baseDB}
	base, err := rd.fullReadout(ctx, bc)
	if err == nil {
		rec.Objects, err = readObjects(ctx, bc)
	}
	bc.Close(ctx)
	if err != nil {
		return nil, nil, err
	}
	if _, err := run(ctx, admin, "DROP DATABASE "+baseDB); err != nil {
		return nil, nil, err
	}
	t := &fixtureDB{name: fx, cats: cats, base: base, rend: newRenderer(cats)}
	if rec.Baseline, err = t.rend.baseline(base); err != nil {
		return nil, nil, err
	}
	return t, rec, nil
}

// runCases runs rec.Cases in order on opts.Workers clones at once, each
// case on a clone of its own named clonePrefix and the worker's number, and
// fills rec.Answers.
func (t *fixtureDB) runCases(ctx context.Context, srv *testcontainer.Fresh, rec *Recording, order []int, opts Options, clonePrefix string) error {
	trees := rec.Release >= FirstTreeRelease
	next := make(chan int)
	var mu sync.Mutex
	var firstErr error
	var wg sync.WaitGroup
	for w := 0; w < opts.Workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			wk := &worker{srv: srv, db: fmt.Sprintf("%s%d", clonePrefix, w), template: t.name, cats: t.cats, base: t.base, rend: t.rend, name: opts.Name, trees: trees}
			wk.admin, wk.err = connect(ctx, srv, "postgres", nil)
			if wk.err == nil {
				defer wk.admin.Close(ctx)
			}
			for i := range next {
				g := rec.Cases[i]
				if wk.err != nil {
					continue
				}
				t0 := time.Now()
				a, err := wk.run(ctx, g)
				mu.Lock()
				if err != nil && firstErr == nil {
					firstErr = fmt.Errorf("case %s: %w", g.ID, err)
				}
				if err == nil {
					rec.Answers[g.ID] = a
				}
				rec.CaseTime += time.Since(t0)
				mu.Unlock()
				if err != nil {
					wk.err = err
				}
			}
		}(w)
	}
	for _, i := range order {
		mu.Lock()
		failed := firstErr != nil
		mu.Unlock()
		if failed {
			break
		}
		next <- i
	}
	close(next)
	wg.Wait()
	return firstErr
}

// moveCounters spends 5,000 OIDs and 500 transaction IDs.
func moveCounters(ctx context.Context, pc *pgconn.PgConn) error {
	if _, err := run(ctx, pc, "DO $$ BEGIN FOR i IN 1..5000 LOOP PERFORM lo_unlink(lo_create(0)); END LOOP; END $$"); err != nil {
		return fmt.Errorf("spend OIDs: %w", err)
	}
	if _, err := run(ctx, pc, strings.Repeat("BEGIN; SELECT txid_current(); COMMIT;\n", 500)); err != nil {
		return fmt.Errorf("spend transaction IDs: %w", err)
	}
	return nil
}

// A worker runs cases one after another, each on its own clone.
type worker struct {
	srv      *testcontainer.Fresh
	admin    *pgconn.PgConn
	db       string
	template string // the database each clone copies
	cats     []*catalog
	base     *snapshot
	rend     *renderer
	name     Namer
	trees    bool // read each statement's parse tree
	err      error
}

func (w *worker) run(ctx context.Context, g Generated) (*Answer, error) {
	if _, err := run(ctx, w.admin, "CREATE DATABASE "+w.db+" TEMPLATE "+w.template+" OWNER fx_owner"); err != nil {
		return nil, fmt.Errorf("clone: %w", err)
	}
	a, err := w.onClone(ctx, g)
	if _, derr := run(ctx, w.admin, "DROP DATABASE "+w.db); derr != nil && err == nil {
		err = fmt.Errorf("drop the clone: %w", derr)
	}
	return a, err
}

func (w *worker) onClone(ctx context.Context, g Generated) (*Answer, error) {
	var notices []*pgconn.Notice
	pc, err := connect(ctx, w.srv, w.db, &notices)
	if err != nil {
		return nil, err
	}
	defer pc.Close(ctx)
	rd := &reader{cats: w.cats, db: w.db}
	before := w.base
	mark, err := xidMark(ctx, pc)
	if err != nil {
		return nil, err
	}
	for _, s := range g.Setup {
		if err := execScript(ctx, pc, s); err != nil {
			return nil, fmt.Errorf("setup: %w", err)
		}
	}
	var setupChanges []string
	if len(g.Setup) > 0 {
		path, err := pinPath(ctx, pc)
		if err != nil {
			return nil, err
		}
		if before, err = rd.fastReadout(ctx, pc, w.base, mark); err != nil {
			return nil, err
		}
		if setupChanges, err = w.rend.delta(w.base, before); err != nil {
			return nil, err
		}
		if err := restorePath(ctx, pc, path); err != nil {
			return nil, err
		}
		if mark, err = xidMark(ctx, pc); err != nil {
			return nil, err
		}
	}
	if w.trees {
		// The tree comes as a LOG message; a pretty-printed one breaks lines
		// inside tokens, so it is printed plain.
		if _, err := run(ctx, pc, "SET debug_print_parse = on; SET debug_pretty_print = off; SET client_min_messages = log"); err != nil {
			return nil, err
		}
	}
	notices = nil
	_, stmtErr := run(ctx, pc, g.Statement)
	var got []*pgconn.Notice
	var tree string
	for _, n := range notices {
		if n.SeverityUnlocalized != "LOG" {
			got = append(got, n)
		} else if n.Message == parseTreeMessage && tree == "" {
			// The first is the statement's; a query the statement runs
			// (a foreign key's check) logs its own after it.
			// format_node_dump wraps the tree at a space, an escaped one
			// included, so a backslash before a newline was before a space.
			tree = strings.ReplaceAll(n.Detail, "\\\n", "\\ ")
		}
	}
	if w.trees {
		if _, err := run(ctx, pc, "RESET debug_print_parse; RESET debug_pretty_print; RESET client_min_messages"); err != nil {
			return nil, err
		}
	}
	a := &Answer{Answer: ddlcorpus.Answer{Setup: g.Setup, Statement: g.Statement, SetupChanges: setupChanges}, Tree: tree}
	var pgErr *pgconn.PgError
	switch {
	case stmtErr == nil:
	case errors.As(stmtErr, &pgErr):
		a.Code, a.Routine, a.File, a.Line = pgErr.Code, pgErr.Routine, pgErr.File, int(pgErr.Line)
		if a.Site, err = siteName(w.name, pgErr.File, int(pgErr.Line), pgErr.Routine, pgErr.Message); err != nil {
			return nil, err
		}
		// An error names a temporary schema, pg_temp_7, by the backend
		// that ran it, and the clone by its run: written as what they mean.
		// The answer files hold a message less a final newline.
		a.Message = strings.TrimRight(rd.normalize(pgErr.Message), "\n")
		if pgErr.Code == "23505" && strings.HasPrefix(pgErr.ConstraintName, "pg_") {
			// A catalog's unique index refused a row the statement made,
			// keyed by the oid it gave its object, which the run decides.
			e := *pgErr
			e.Detail = catalogOID.ReplaceAllStringFunc(e.Detail, func(n string) string {
				if v, err := strconv.Atoi(n); err == nil && v >= firstNormalOID {
					return "{oid}"
				}
				return n
			})
			pgErr = &e
		}
		for _, l := range errorLines(pgErr) {
			a.Lines = append(a.Lines, rd.normalize(l))
		}
	default:
		return nil, stmtErr
	}
	for _, n := range got {
		// get_object_address looks a name up again when an invalidation
		// arrived meanwhile, which another clone's CREATE DATABASE sends,
		// so a notice its lookup raises (a %TYPE reference converted)
		// comes once or twice by the run: a repeat is written once.
		t := rd.normalize(noticeText(n))
		if k := len(a.Notes); k > 0 && a.Notes[k-1] == t {
			continue
		}
		a.Notes = append(a.Notes, t)
	}
	if _, err := pinPath(ctx, pc); err != nil {
		return nil, err
	}
	after, err := rd.fastReadout(ctx, pc, before, mark)
	if err != nil {
		return nil, err
	}
	if a.Changes, err = w.rend.delta(before, after); err != nil {
		return nil, err
	}
	return a, nil
}

// catalogOID finds the numbers of a catalog key's detail; those from
// FirstNormalObjectId on are oids the run gave.
var catalogOID = regexp.MustCompile(`\b[0-9]+\b`)

const firstNormalOID = 16384

// compareRecordings lists every way two recordings of a release differ.
func compareRecordings(a, b *Recording) []string {
	var out []string
	if a.Baseline != b.Baseline {
		out = append(out, "baseline:\n"+lineDiff(a.Baseline, b.Baseline))
	}
	if a.Objects.Text() != b.Objects.Text() {
		out = append(out, "objects:\n"+lineDiff(a.Objects.Text(), b.Objects.Text()))
	}
	for _, id := range sortedKeys(a.Answers) {
		x, y := a.Answers[id], b.Answers[id]
		if y == nil {
			out = append(out, id+": only in the first recording")
			continue
		}
		if x.Text() != y.Text() {
			out = append(out, id+":\n"+lineDiff(x.Text(), y.Text()))
		}
		if x.SetupText() != y.SetupText() {
			out = append(out, id+", its setup:\n"+lineDiff(x.SetupText(), y.SetupText()))
		}
	}
	for id := range b.Answers {
		if a.Answers[id] == nil {
			out = append(out, id+": only in the second recording")
		}
	}
	return out
}

// lineDiff writes the lines only one text holds, each under the nearest
// line above it that is not indented, which is its row's header.
func lineDiff(a, b string) string {
	only := func(x, y string) []string {
		count := map[string]int{}
		for _, l := range strings.Split(y, "\n") {
			count[l]++
		}
		var out []string
		header := ""
		for _, l := range strings.Split(x, "\n") {
			if !strings.HasPrefix(l, " ") {
				header = l
			}
			if count[l] > 0 {
				count[l]--
				continue
			}
			if header != l {
				out = append(out, "    "+header+"  ⟶  "+strings.TrimSpace(l))
			} else {
				out = append(out, "    "+l)
			}
		}
		return out
	}
	var s []string
	for _, l := range only(a, b) {
		s = append(s, "  first:"+l)
	}
	for _, l := range only(b, a) {
		s = append(s, "  second:"+l)
	}
	sort.Strings(s)
	return strings.Join(s, "\n")
}
