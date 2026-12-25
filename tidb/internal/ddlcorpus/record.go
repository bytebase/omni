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
	"slices"
	"strconv"
	"strings"
	"time"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

// Options are how a recording of a TiDB target runs. It has no trace run:
// the server's log names a refusal's site, and the release's parser, which is
// a Go package, a statement's grammar forms.
type Options struct {
	ddlcorpus.Options
	// Source is the path of the release's source tarball, which holds its
	// parser; "" reads no forms.
	Source string
	// LogDir is a host directory the servers write their logs under, a
	// directory each.
	LogDir string
	// Part says that Only keeps a part of a recording made in several, whose
	// forms file is still every case's.
	Part bool
}

// InFamilies accepts the ids of the cases of families, mutations among them.
func InFamilies(c *ddlcorpus.Corpus, families []string) (func(id string) bool, error) {
	in := map[string]bool{}
	for _, name := range families {
		i := slices.IndexFunc(c.Families, func(f *ddlcorpus.Family) bool { return f.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("the corpus has no family %s", name)
		}
		for _, cs := range c.Families[i].Cases {
			in[cs.ID] = true
		}
	}
	return func(id string) bool {
		written, _, _ := strings.Cut(id, "/")
		return in[written]
	}, nil
}

// Record records a target (ddlcorpus.Record) on servers of pin.
func Record(ctx context.Context, c *ddlcorpus.Corpus, pin enginetest.Pin, t ddlcorpus.Target, opts Options) (*ddlcorpus.Recording, error) {
	// The driver logs every connection a starting server drops.
	_ = gomysql.SetLogger(log.New(io.Discard, "", 0))
	fixture, err := splitFixture(c.FixtureScript(t.Release))
	if err != nil {
		return nil, err
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	e := engine{pin: pin, target: t, fixture: fixture, opts: opts}
	var eng ddlcorpus.Engine = &e
	var forms *formReader
	if opts.Source != "" {
		r, err := releaseOf(t.Release)
		if err != nil {
			return nil, err
		}
		if forms, err = newFormReader(ctx, opts.Source, r.parser); err != nil {
			return nil, err
		}
		defer forms.Close()
		eng = &formEngine{e, forms}
	}
	rec, err := ddlcorpus.Record(ctx, c, t, eng, opts.Options)
	if err != nil {
		return nil, err
	}
	rec.Pin = pin
	if opts.Part && forms != nil {
		cases, err := c.Generate(t, rec.Objects)
		if err != nil {
			return nil, err
		}
		for _, g := range cases {
			if _, ok := rec.Forms[g.ID]; ok {
				continue
			}
			if rec.Forms[g.ID], err = forms.Forms(ctx, g); err != nil {
				return nil, fmt.Errorf("%s: read its forms: %w", g.ID, err)
			}
		}
	}
	return rec, nil
}

// FormsText is the target's forms file: each form its cases take, those a part
// did not run among them, and the first case that takes it.
func FormsText(c *ddlcorpus.Corpus, rec *ddlcorpus.Recording) (string, error) {
	cases, err := c.Generate(rec.Target, rec.Objects)
	if err != nil {
		return "", err
	}
	return ddlcorpus.FormsText(&ddlcorpus.Recording{Cases: cases, Forms: rec.Forms}), nil
}

// An engine is what recording one target asks of TiDB.
type engine struct {
	pin     enginetest.Pin
	target  ddlcorpus.Target
	fixture []fixtureStmt
	opts    Options
}

// A formEngine is an engine that reads grammar forms too
// (ddlcorpus.FormReader).
type formEngine struct {
	engine
	*formReader
}

func (e *engine) Start(ctx context.Context, run ddlcorpus.Run, i int) (ddlcorpus.Server, error) {
	return e.start(ctx, filepath.Join(e.opts.LogDir, fmt.Sprintf("%s-run%d-%d", e.target.Release, run+1, i)))
}

func (e *engine) Objects(baseline *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	return objectsOf(baseline)
}

// CheckEvery is 1: a repair is held to the baseline after every case.
func (e *engine) CheckEvery() int { return 1 }

// mostCases is how many cases a server runs before another takes its place:
// TiDB and its store in memory grow with every one.
const mostCases = 500

// logEvery is how often, in cases, a server's memory is logged.
const logEvery = 50

// A server is a TiDB server cases run on, one at a time.
type server struct {
	engine *engine
	logDir string
	srv    *testcontainer.Fresh
	db     *sql.DB
	reader *reader
	base   *schema           // the fixture, as the first read found it
	now    *schema           // what the last read found
	global map[string]string // the global variables, as the server started
	ran    ddlcorpus.Generated
	ok     bool // the case's statement succeeded
	cases  int

	// The session of the case that is open.
	conn *sql.Conn
	end  func()
	id   int64
	// temporary is what SHOW CREATE writes of the local temporary tables the
	// case's session held at its end, which no other session sees.
	temporary map[string]string

	repairs, whole int
	repairing      time.Duration
}

func (e *engine) start(ctx context.Context, logDir string) (ddlcorpus.Server, error) {
	_ = os.RemoveAll(logDir)
	srv, err := testcontainer.StartFresh(ctx, e.pin, logDir)
	if err != nil {
		return nil, err
	}
	s := &server{engine: e, logDir: logDir, srv: srv}
	if err := s.build(ctx); err != nil {
		s.Close()
		return nil, fmt.Errorf("build the fixture: %w", err)
	}
	return s, nil
}

// build sets the server up and builds the fixture.
func (s *server) build(ctx context.Context) error {
	var err error
	if s.db, err = s.srv.Open(); err != nil {
		return err
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		// A DDL job that fails is tried again up to this many times, a second
		// apart, with every later job waiting.
		"SET GLOBAL tidb_ddl_error_count_limit = 1",
		// TiDB puts off collecting garbage until its heap nears 60% of the
		// limit it takes from the container (util/gctuner), so a server of
		// 6.5.12 held 1.7 GB of its 2 GB, most of it garbage.
		"SET GLOBAL tidb_enable_gogc_tuner = OFF",
		// The database every server starts with, which no case is about.
		"DROP DATABASE test",
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	if s.global, err = globals(ctx, conn); err != nil {
		return err
	}
	for _, f := range s.engine.fixture {
		if _, err := conn.ExecContext(ctx, f.text); err != nil {
			return fmt.Errorf("%s: %w", f.text, err)
		}
	}
	// The reader keeps this session, which no case's settings reach.
	s.reader, err = newReader(ctx, s.srv, conn)
	return err
}

// Close logs what the server took and removes it.
func (s *server) Close() {
	if s.db != nil {
		_ = s.db.Close()
	}
	if s.cases > 0 {
		s.engine.opts.Log("%s: %s: %d cases, %d repairs in %s, %d of them of the whole fixture; %s",
			s.engine.target, filepath.Base(s.logDir), s.cases, s.repairs, s.repairing.Round(time.Millisecond), s.whole, s.memory())
	}
	s.srv.Terminate()
}

// memory is what the server's container holds, as a log says it.
func (s *server) memory() string {
	m, err := s.srv.Memory(context.Background())
	if err != nil {
		return fmt.Sprintf("its memory is unknown: %v", err)
	}
	return m.String()
}

// Restart starts another server as s was started, with a log directory of
// its own.
func (s *server) Restart(ctx context.Context) (ddlcorpus.Server, error) {
	s.Close()
	return s.engine.start(ctx, s.logDir+"+")
}

// session is a session of its own, closed by end: a case's settings, locks
// and temporary tables die with it.
func (s *server) session(ctx context.Context) (*sql.Conn, func(), error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	return conn, func() {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		_ = conn.Close()
	}, nil
}

// setsGlobal finds a statement that may set a global variable.
var setsGlobal = regexp.MustCompile(`(?is)\bSET\b.*\bGLOBAL\b`)

// Reset sets the global variables a case set back, and repairs what it
// changed: the objects of the fixture the last readout found otherwise, and
// those the case names, whose rows it may have changed, unless it was refused
// and had no setup.
func (s *server) Reset(ctx context.Context) error {
	if s.cases >= mostCases {
		return fmt.Errorf("%w: it ran %d cases", ddlcorpus.ErrRuined, s.cases)
	}
	if s.cases == 0 {
		return nil
	}
	if s.cases%logEvery == 0 {
		s.engine.opts.Log("%s: %s: after %d cases, %s", s.engine.target, filepath.Base(s.logDir), s.cases, s.memory())
	}
	text := strings.Join(append(append([]string(nil), s.ran.Setup...), s.ran.Statement), "\n")
	if setsGlobal.MatchString(text) {
		if err := s.restoreGlobals(ctx); err != nil {
			return err
		}
	}
	if !s.ok && len(s.ran.Setup) == 0 {
		text = ""
	}
	d := damageOf(s.base, s.now, text)
	if d.none() {
		return nil
	}
	start := time.Now()
	defer func() { s.repairs++; s.repairing += time.Since(start) }()
	if d.whole {
		s.whole++
	}
	conn, end, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer end()
	if err := repair(ctx, conn, d, s.now, s.engine.fixture); err != nil {
		return fmt.Errorf("%w: %s: %w", ddlcorpus.ErrRuined, s.ran.ID, err)
	}
	return nil
}

// globals are the server's global variables.
func globals(ctx context.Context, conn *sql.Conn) (map[string]string, error) {
	rs, err := query(ctx, conn, "SHOW GLOBAL VARIABLES")
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, r := range rs.rows {
		out[r[0].String] = r[1].String
	}
	return out, nil
}

// restoreGlobals sets each global variable a case left otherwise back.
func (s *server) restoreGlobals(ctx context.Context) error {
	conn, end, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer end()
	for pass := 0; ; pass++ {
		now, err := globals(ctx, conn)
		if err != nil {
			return err
		}
		var other []string
		for _, name := range sortedKeys(s.global) {
			if now[name] != s.global[name] {
				other = append(other, name)
			}
		}
		if len(other) == 0 {
			return nil
		}
		if pass > 0 {
			return fmt.Errorf("%w: %s: it left the global variables %s set", ddlcorpus.ErrRuined, s.ran.ID, strings.Join(other, ", "))
		}
		for _, name := range other {
			if _, err := conn.ExecContext(ctx, "SET GLOBAL "+quote(name)+" = "+sqlString(s.global[name])); err != nil {
				return fmt.Errorf("%w: %s: %w", ddlcorpus.ErrRuined, s.ran.ID, err)
			}
		}
	}
}

// Facts is not asked for: every reset is followed by a whole readout.
func (s *server) Facts(context.Context) (*ddlcorpus.Snapshot, error) { return nil, nil }

// Begin opens the case's session.
func (s *server) Begin(ctx context.Context, g ddlcorpus.Generated) (err error) {
	s.cases++
	s.ran, s.ok, s.temporary = g, false, nil
	if s.conn, s.end, err = s.session(ctx); err != nil {
		return err
	}
	return s.conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&s.id)
}

func (s *server) Setup(ctx context.Context, stmt string) error {
	_, err := s.conn.ExecContext(ctx, stmt)
	if err != nil {
		return notMemory(err)
	}
	return nil
}

// notMemory is err, or, for TiDB's own limit on memory, an error the engine's
// answers cannot hold: TiDB cancels the statement that takes the most when the
// server is near its limit, whatever the statement.
func notMemory(err error) error {
	var me *gomysql.MySQLError
	if errors.As(err, &me) && (me.Number == 8175 || me.Number == 8176) {
		return fmt.Errorf("TiDB canceled a statement to save memory: %d %s", me.Number, me.Message)
	}
	return err
}

// Execute runs the case's statement: ok and the rows it affected, or the
// error and its site; then the warnings it left.
func (s *server) Execute(ctx context.Context, stmt string, a *ddlcorpus.Answer) error {
	from, err := fileSize(s.srv.Log())
	if err != nil {
		return err
	}
	res, err := s.conn.ExecContext(ctx, stmt)
	err = notMemory(err)
	var me *gomysql.MySQLError
	switch {
	case err == nil:
		s.ok = true
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		a.Lines = append(a.Lines, fmt.Sprintf("rows affected: %d", n))
	case errors.As(err, &me):
		a.Code = strconv.Itoa(int(me.Number))
		a.Message = me.Message
		a.Lines = append(a.Lines, "sqlstate: "+string(me.SQLState[:]))
		// The server logs an error before it sends it.
		log, err := readFrom(s.srv.Log(), from)
		if err != nil {
			return err
		}
		s.site(loggedErrors(log, s.id), a)
	default:
		return err
	}
	a.Notes, err = warnings(ctx, s.conn, me)
	return err
}

const (
	// noSite is the site of a refusal the log holds no stack of.
	noSite = "none"
	// syntaxError is the number of an error the grammar raises, which has no
	// site.
	syntaxError = "1064"
)

// site names the site of an answer from the errors its statement logged.
func (s *server) site(errs []loggedError, a *ddlcorpus.Answer) {
	at, _, ok := siteOf(errs, a.Code)
	switch {
	case ok && !strings.HasPrefix(at.fn, "parser."):
		a.Site, a.File, a.Line = at.fn, at.file, at.line
	case a.Code != syntaxError:
		a.Site = noSite
	}
}

// warnings reads what SHOW WARNINGS lists after a statement, less the error
// the statement answered.
func warnings(ctx context.Context, conn *sql.Conn, answered *gomysql.MySQLError) ([]string, error) {
	rs, err := query(ctx, conn, "SHOW WARNINGS")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rs.rows {
		level, code, msg := r[0].String, r[1].String, r[2].String
		if answered != nil && level == "Error" && code == strconv.Itoa(int(answered.Number)) && msg == answered.Message {
			continue
		}
		out = append(out, fmt.Sprintf("%s: %s %s", strings.ToLower(level), code, ddlcorpus.IndentLines(msg, "          ")))
	}
	return out, nil
}

// End reads what only the case's session sees, and ends it: what is left
// behind it is what the statement did.
func (s *server) End() {
	s.temporary = s.localTemporary(context.Background())
	s.end()
	s.conn = nil
}

// createsTemporary finds the local temporary tables a case makes.
var createsTemporary = regexp.MustCompile("(?i)\\bCREATE\\s+TEMPORARY\\s+TABLE\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?((?:`[^`]+`|[a-z0-9_]+)(?:\\.(?:`[^`]+`|[a-z0-9_]+))?)")

// localTemporary is what SHOW CREATE writes of each local temporary table the
// open session holds, of those the case makes.
func (s *server) localTemporary(ctx context.Context) map[string]string {
	out := map[string]string{}
	for _, stmt := range append(append([]string(nil), s.ran.Setup...), s.ran.Statement) {
		for _, m := range createsTemporary.FindAllStringSubmatch(stmt, -1) {
			rs, err := query(ctx, s.conn, "SHOW CREATE TABLE "+m[1])
			if err != nil {
				continue // gone, or never made
			}
			if text := rs.rows[0][1].String; strings.HasPrefix(text, "CREATE TEMPORARY TABLE") {
				out[strings.ReplaceAll(m[1], "`", "")] = text
			}
		}
	}
	return out
}

// Read reads the server's schema on the reader's session, and the case's
// local temporary tables on its own, or as they were at its end.
func (s *server) Read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	snap, now, err := s.reader.read(ctx)
	if err != nil {
		return nil, err
	}
	s.now = now
	if s.base == nil {
		s.base = now
	}
	temporary := s.temporary
	if s.conn != nil {
		temporary = s.localTemporary(ctx)
	}
	s.temporary = nil
	for name, text := range temporary {
		if err := snap.Add("show create temporary table", name, &ddlcorpus.Row{Name: name, Cols: map[string]string{"text": text}}); err != nil {
			return nil, err
		}
	}
	return snap, nil
}

var (
	died        = regexp.MustCompile(`(?m)^(?:panic|fatal error): .*$`)
	outOfMemory = regexp.MustCompile(`(?i)out of memory|cannot allocate memory`)
)

// Crashed reads why the server died: a panic or a fatal error the Go runtime
// wrote to standard error. A server the kernel killed for its memory, or one
// that ran out of it, says nothing of the case.
func (s *server) Crashed() *ddlcorpus.Death {
	deadline := time.Now().Add(5 * time.Second)
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		up := s.db.PingContext(context.Background()) == nil
		if up && time.Since(start) > time.Second {
			return nil
		}
		if !up {
			if killed, err := s.srv.OutOfMemory(context.Background()); err != nil || killed {
				s.engine.opts.Log("%s: %s: the server ran out of memory (%v)", s.engine.target, s.ran.ID, err)
				return nil
			}
			if what := died.FindString(s.srv.Stderr()); what != "" {
				if outOfMemory.MatchString(what) {
					return nil
				}
				return &ddlcorpus.Death{What: what}
			}
		}
		if time.Now().After(deadline) {
			return nil
		}
	}
}

func fileSize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// readFrom reads a file from an offset to its end.
func readFrom(path string, from int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return "", err
	}
	b, err := io.ReadAll(f)
	return string(b), err
}
