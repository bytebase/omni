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

	"github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	"github.com/bytebase/omni/mariadb/parser"
)

// The memory each container of a recording may take. A server takes about
// 310 MB with its data directory, gdb without symbols adds under 150, and gdb
// with the symbols of a release takes from one gigabyte to three.
const (
	serverMemory  = 512 << 20
	tracedMemory  = 640 << 20
	symbolsMemory = 3 << 30
)

// serverCases is how many cases a server runs before another takes its place:
// what it holds grows with them, and it dies at its limit.
const serverCases = 1500

// Options are how a recording runs.
type Options struct {
	ddlcorpus.Options
	// Symbols is the path of the release's symbol package, and Grammar that
	// of its sql_yacc.yy.
	Symbols, Grammar string
	// LogDir is a host directory the servers write their error logs and
	// traces under, a directory each.
	LogDir string
}

// Record records a target (ddlcorpus.Record) on servers of pin.
func Record(ctx context.Context, c *ddlcorpus.Corpus, pin enginetest.Pin, t ddlcorpus.Target, opts Options) (*ddlcorpus.Recording, error) {
	// The driver logs every connection a starting server drops.
	_ = mysql.SetLogger(log.New(io.Discard, "", 0))
	e := &engine{corpus: c, pin: pin, target: t, opts: opts, rules: map[string][]yaccRule{}}
	if opts.Trace && !opts.Sweep {
		src, err := os.ReadFile(opts.Grammar)
		if err != nil {
			return nil, err
		}
		for parser := range grammarOf {
			if e.rules[parser], err = yaccRules(string(src), parser); err != nil {
				return nil, fmt.Errorf("%s: %w", opts.Grammar, err)
			}
		}
		if e.symbols, err = startSymbolizer(ctx, pin, testcontainer.FreshOptions{
			Memory: symbolsMemory, Symbols: opts.Symbols, LogDir: filepath.Join(opts.LogDir, "symbols"), Files: scriptFiles()}); err != nil {
			return nil, err
		}
	}
	rec, err := ddlcorpus.Record(ctx, c, t, e, opts.Options)
	if e.symbols != nil {
		e.closed("the symbols", e.symbols.srv)
	}
	if err != nil {
		return nil, errors.Join(append([]error{err}, e.killed...)...)
	}
	for _, err := range e.killed {
		rec.Problems = append(rec.Problems, err.Error())
	}
	rec.Pin = pin
	return rec, nil
}

// An engine is what recording one target asks of MariaDB.
type engine struct {
	corpus  *ddlcorpus.Corpus
	pin     enginetest.Pin
	target  ddlcorpus.Target
	opts    Options
	symbols *symbolizer
	rules   map[string][]yaccRule // by parser

	mu     sync.Mutex
	killed []error // containers the kernel killed something in
}

// closed reads what a container took before it goes, and removes it. A
// server killed for memory says nothing of the release: the recording fails.
func (e *engine) closed(what string, srv *testcontainer.Fresh) {
	m, killed, err := srv.Memory(context.Background())
	switch {
	case err != nil:
		e.log("%s: %s: its memory is unknown: %v", e.target, what, err)
	case m.Peak > 0:
		e.log("%s: %s took %d MB at its peak, and holds %d in its processes and %d in its data", e.target, what, m.Peak>>20, m.Processes>>20, m.Data>>20)
	}
	srv.Terminate()
	if killed {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.killed = append(e.killed, fmt.Errorf("%s: %s: something in its container was killed, by the kernel for memory or from outside", e.target, what))
	}
}

func (e *engine) log(format string, args ...any) {
	if e.opts.Log != nil {
		e.opts.Log(format, args...)
	}
}

func (e *engine) Start(ctx context.Context, run ddlcorpus.Run, i int) (ddlcorpus.Server, error) {
	o := testcontainer.FreshOptions{Memory: serverMemory, LogDir: filepath.Join(e.opts.LogDir, fmt.Sprintf("%s-%s-%d", e.target.Release, e.target.Profile, i))}
	if run == ddlcorpus.TraceRun {
		o.Memory, o.Symbols, o.Files = tracedMemory, e.opts.Symbols, scriptFiles()
	}
	return e.start(ctx, o)
}

func (e *engine) Objects(baseline *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	return objectsOf(baseline)
}

func (e *engine) CheckEvery() int { return 20 }

// A server is a MariaDB server cases run on, one at a time.
type server struct {
	engine *engine
	srv    *testcontainer.Fresh
	opts   testcontainer.FreshOptions
	db     *sql.DB
	conn   *sql.Conn // the session of the case that is open
	end    func()    // closes it
	ruined bool      // the case before named the server's own databases
	resets int       // how many cases it reset the fixture for

	tracer  *tracer         // of the trace run: gdb, with the script it runs
	checked map[string]bool // the parsers whose rules were held to the server's
}

// start starts a server and builds the fixture on it.
func (e *engine) start(ctx context.Context, o testcontainer.FreshOptions) (ddlcorpus.Server, error) {
	if err := os.RemoveAll(o.LogDir); err != nil {
		return nil, err
	}
	srv, err := testcontainer.StartFresh(ctx, e.pin, o)
	if err != nil {
		return nil, err
	}
	s := &server{engine: e, srv: srv, opts: o, checked: map[string]bool{}}
	if s.db, err = srv.Open(""); err != nil {
		srv.Terminate()
		return nil, err
	}
	conn, end, err := s.session(ctx)
	if err == nil {
		err = checkRelations(ctx, conn, e.target.Release)
		end()
	}
	if err == nil {
		err = s.build(ctx)
	}
	if err != nil {
		s.Close()
		return nil, fmt.Errorf("build the fixture: %w", err)
	}
	return s, nil
}

func (s *server) Close() {
	_ = s.db.Close()
	s.engine.closed(filepath.Base(s.opts.LogDir), s.srv)
}

// Restart starts another server as s was started, with a log directory of
// its own.
func (s *server) Restart(ctx context.Context) (ddlcorpus.Server, error) {
	o := s.opts
	o.LogDir += "+"
	s.Close()
	return s.engine.start(ctx, o)
}

// Read reads the server's schema on a session of its own.
func (s *server) Read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	return s.readout(ctx, false)
}

// Facts reads the relation that holds each table's id, which building the
// fixture again changes.
func (s *server) Facts(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	return s.readout(ctx, true)
}

func (s *server) readout(ctx context.Context, factsOnly bool) (*ddlcorpus.Snapshot, error) {
	conn, end, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	defer end()
	if _, err := conn.ExecContext(ctx, readoutSession); err != nil {
		return nil, err
	}
	return readout(ctx, conn, s.engine.target.Release, factsOnly)
}

// session is a session of its own, closed by end: a case's settings and
// locks die with it.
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

// Reset drops every database a user made and builds the fixture again. A
// server that refuses either is one the case before ruined, as an over-long
// path does, which leaves a directory DROP DATABASE cannot remove; and so is
// one whose own databases a case named, which MariaDB lets root drop. One
// that has run serverCases cases gives its place up the same way.
func (s *server) Reset(ctx context.Context) error {
	if s.ruined {
		return fmt.Errorf("%w: it named the server's own databases", ddlcorpus.ErrRuined)
	}
	if s.resets++; s.resets > serverCases {
		return fmt.Errorf("%w: it has run %d cases, and its memory grows with them", ddlcorpus.ErrRuined, serverCases)
	}
	err := s.build(ctx)
	if _, ok := errors.AsType[*mysql.MySQLError](err); ok {
		return fmt.Errorf("%w: %w", ddlcorpus.ErrRuined, err)
	}
	return err
}

func (s *server) build(ctx context.Context) error {
	conn, end, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer end()
	_, dbs, err := query2(ctx, conn, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME "+userSchema)
	if err != nil {
		return err
	}
	// A foreign key from one database to another holds its parent's
	// database from being dropped first.
	if _, err := conn.ExecContext(ctx, "SET SESSION foreign_key_checks = 0"); err != nil {
		return err
	}
	for _, d := range dbs {
		if _, err := conn.ExecContext(ctx, "DROP DATABASE "+quote(d[0])); err != nil {
			return err
		}
	}
	if _, err := conn.ExecContext(ctx, "SET SESSION foreign_key_checks = DEFAULT"); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, s.engine.corpus.FixtureScript(s.engine.target.Release))
	return err
}

// ownDatabase finds a name in one of the server's own databases.
var ownDatabase = regexp.MustCompile("(?i)\\b(?:mysql|sys|performance_schema)`?\\s*\\.|\\b(?:DATABASE|SCHEMA)\\b[^;]*\\b(?:mysql|sys|performance_schema)\\b")

// Begin opens the case's session.
func (s *server) Begin(ctx context.Context, g ddlcorpus.Generated) (err error) {
	s.ruined = ownDatabase.MatchString(strings.Join(append(g.Setup, g.Statement), ";"))
	s.conn, s.end, err = s.session(ctx)
	return err
}

func (s *server) Setup(ctx context.Context, stmt string) error {
	_, err := s.conn.ExecContext(ctx, stmt)
	return err
}

func (s *server) Execute(ctx context.Context, stmt string, a *ddlcorpus.Answer) error {
	return execute(ctx, s.conn, stmt, a)
}

// End ends the case's session before the readout, so that nothing it holds
// (a lock, a transaction) stands in the readout's way.
func (s *server) End() { s.end() }

// tempName is the name of a table ALTER TABLE builds and renames into place
// (#sql-alter-<pid>-<connection>, #sql-backup-...), which an error or a
// warning may name: it differs from one session and server to the next.
var tempName = regexp.MustCompile("#sql[0-9a-z]*-[0-9a-z_-]+")

func clean(s string) string { return tempName.ReplaceAllString(s, "#sql-*") }

// execute runs a statement and writes its result into a: ok and the rows
// it affected, or the error; then the warnings it left.
func execute(ctx context.Context, conn *sql.Conn, stmt string, a *ddlcorpus.Answer) error {
	res, err := conn.ExecContext(ctx, stmt)
	var me *mysql.MySQLError
	switch {
	case err == nil:
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		a.Lines = append(a.Lines, fmt.Sprintf("rows affected: %d", n))
	case errors.As(err, &me):
		a.Code = strconv.Itoa(int(me.Number))
		a.Message = clean(me.Message)
		a.Lines = append(a.Lines, "sqlstate: "+string(me.SQLState[:]))
	default:
		return err
	}
	_, rows, err := query2(ctx, conn, "SHOW WARNINGS")
	if err != nil {
		return err
	}
	for _, r := range rows { // Level, Code, Message
		if me != nil && r[0] == "Error" && r[1] == a.Code && r[2] == me.Message {
			continue
		}
		a.Notes = append(a.Notes, fmt.Sprintf("%s: %s %s", strings.ToLower(r[0]), r[1], ddlcorpus.IndentLines(clean(r[2]), "          ")))
	}
	return nil
}

// trace has gdb run a script on the server, in place of the one it runs.
func (s *server) trace(ctx context.Context, script string) (err error) {
	if s.tracer != nil {
		if s.tracer.script == script {
			return nil
		}
		if err := s.tracer.detach(func() error { _, err := s.db.ExecContext(ctx, "DO 0"); return err }); err != nil {
			return err
		}
	}
	s.tracer, err = attach(ctx, s.srv, script)
	return err
}

// traced runs fn and returns what the script the server is traced by wrote
// meanwhile.
func (s *server) traced(file string, fn func() error) (string, error) {
	path := filepath.Join(s.srv.LogDir, file)
	from, err := fileSize(path)
	if err != nil {
		return "", err
	}
	if err := fn(); err != nil {
		return "", err
	}
	to, err := fileSize(path)
	if err != nil {
		return "", err
	}
	return readRange(path, from, to)
}

// Forms prepares a case's statement, which parses it and runs nothing, and
// returns the grammar rules the parse reduced. Of a case's setup it runs
// what chooses how the statement is read (sql_mode, the character set, the
// default database), and nothing that changes the fixture.
func (s *server) Forms(ctx context.Context, g ddlcorpus.Generated) ([]string, error) {
	if err := s.trace(ctx, "forms"); err != nil {
		return nil, err
	}
	conn, end, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	defer end()
	for _, setup := range g.Setup {
		for _, seg := range parser.Split(setup) {
			if seg.Empty() || !readsAs(seg.Text) {
				continue
			}
			if _, err := conn.ExecContext(ctx, seg.Text); err != nil {
				return nil, ddlcorpus.SetupError{Stmt: seg.Text, Err: err}
			}
		}
	}
	text, err := s.traced("forms.txt", func() error {
		_, err := conn.ExecContext(ctx, "PREPARE omni_form FROM "+sqlString(g.Statement))
		if _, ok := errors.AsType[*mysql.MySQLError](err); ok {
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.readForms(text)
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
		return !strings.Contains(up, "GLOBAL") && !strings.Contains(up, "TRANSACTION") && !strings.Contains(up, "AUTOCOMMIT")
	}
	return false
}

// Site runs a refused case again with gdb stopping at each error, and names
// the site of the one it answered.
func (s *server) Site(ctx context.Context, g ddlcorpus.Generated) (*ddlcorpus.Answer, []string, error) {
	if err := s.trace(ctx, "sites"); err != nil {
		return nil, nil, err
	}
	conn, end, err := s.session(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer end()
	for _, stmt := range g.Setup {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return nil, nil, ddlcorpus.SetupError{Stmt: stmt, Err: err}
		}
	}
	a := &ddlcorpus.Answer{}
	text, err := s.traced("sites.txt", func() error { return execute(ctx, conn, g.Statement, a) })
	if err != nil {
		return nil, nil, err
	}
	all, err := parseRaised(text)
	if err != nil {
		return nil, nil, err
	}
	code, _ := strconv.Atoi(a.Code)
	site, stack, err := siteOf(all, code, s.engine.symbols.name)
	if err != nil {
		return nil, nil, err
	}
	a.Site, a.File, a.Line = site.fn, site.file, site.line
	return a, stack, nil
}

var (
	assertion = regexp.MustCompile("(?:^|/)((?:sql|storage|include|mysys|strings)/[^:]+:[0-9]+): .*Assertion `(.*)' failed")
	signal    = regexp.MustCompile(`(?:mariadbd|mysqld) got (signal [0-9]+)`)
)

// Crashed reads why the server died, nil if it is up and its log says
// nothing of a crash: a server killed for memory writes nothing, and its
// container exits as one that crashed may, with status 0. A dying server can
// still answer a ping while it writes its stack, and its log can lag its
// death, so it looks for a second.
func (s *server) Crashed() *ddlcorpus.Death {
	deadline := time.Now().Add(5 * time.Second)
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		if b, err := os.ReadFile(filepath.Join(s.srv.LogDir, "error.log")); err == nil {
			if m := assertion.FindAllStringSubmatch(string(b), -1); len(m) > 0 {
				last := m[len(m)-1]
				return &ddlcorpus.Death{What: "asserts " + last[2], Site: "asserts " + last[2], File: last[1]}
			}
			if m := signal.FindAllStringSubmatch(string(b), -1); len(m) > 0 {
				what := "got " + m[len(m)-1][1]
				return &ddlcorpus.Death{What: what, Site: what, File: "?"}
			}
		}
		up := s.db.PingContext(context.Background()) == nil
		if up && time.Since(start) > time.Second || time.Now().After(deadline) {
			return nil
		}
	}
}

// sqlString writes s as a string literal under a sql_mode that does not hold
// NO_BACKSLASH_ESCAPES.
func sqlString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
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
