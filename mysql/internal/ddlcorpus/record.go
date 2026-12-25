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
	"time"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
	"github.com/bytebase/omni/mysql/parser"
)

// Options are how a recording of a MySQL target runs. Its trace run is on
// the release's debug build, which names each refusal's site and each
// statement's forms.
type Options struct {
	ddlcorpus.Options
	// DebugPackage is the path of the package that holds the release's
	// debug build, or "" when its image holds the build.
	DebugPackage string
	// LogDir is a host directory the servers write their error logs and
	// traces under, a directory each.
	LogDir string
}

// Record records a target (ddlcorpus.Record) on servers of pin.
func Record(ctx context.Context, c *ddlcorpus.Corpus, pin enginetest.Pin, t ddlcorpus.Target, opts Options) (*ddlcorpus.Recording, error) {
	lctn, err := LowerCaseTableNames(t.Profile)
	if err != nil {
		return nil, err
	}
	// The driver logs every connection a starting server drops.
	_ = gomysql.SetLogger(log.New(io.Discard, "", 0))
	rec, err := ddlcorpus.Record(ctx, c, t, &engine{corpus: c, pin: pin, target: t, lctn: lctn, opts: opts}, opts.Options)
	if err != nil {
		return nil, err
	}
	rec.Pin = pin
	return rec, nil
}

// An engine is what recording one target asks of MySQL.
type engine struct {
	corpus *ddlcorpus.Corpus
	pin    enginetest.Pin
	target ddlcorpus.Target
	lctn   int
	opts   Options
}

func (e *engine) Start(ctx context.Context, run ddlcorpus.Run, i int) (ddlcorpus.Server, error) {
	// Every server logs to the host, which tells a crash.
	o := testcontainer.FreshOptions{LowerCaseTableNames: e.lctn}
	o.LogDir = filepath.Join(e.opts.LogDir, fmt.Sprintf("%s-%s-%d", e.target.Release, e.target.Profile, i))
	_ = os.RemoveAll(o.LogDir)
	if run == ddlcorpus.TraceRun {
		o.Debug, o.DebugPackage = true, e.opts.DebugPackage
	}
	return startServer(ctx, e.pin, o, e.corpus.FixtureScript(e.target.Release), e.target.Release)
}

func (e *engine) Objects(baseline *ddlcorpus.Snapshot) []ddlcorpus.FixtureObject {
	return objectsOf(baseline)
}

func (e *engine) CheckEvery() int { return 20 }

// A server is a MySQL server cases run on, one at a time.
type server struct {
	srv     *testcontainer.Fresh
	opts    testcontainer.FreshOptions
	db      *sql.DB
	fixture string
	release ddlcorpus.Version
	conn    *sql.Conn // the session of the case that is open
	end     func()    // closes it
}

// startServer starts a server and builds the fixture on it.
func startServer(ctx context.Context, pin enginetest.Pin, o testcontainer.FreshOptions, fixture string, release ddlcorpus.Version) (ddlcorpus.Server, error) {
	srv, err := testcontainer.StartFresh(ctx, pin, o)
	if err != nil {
		return nil, err
	}
	db, err := srv.Open("")
	if err != nil {
		srv.Terminate()
		return nil, err
	}
	s := &server{srv: srv, opts: o, db: db, fixture: fixture, release: release}
	if err := s.Reset(ctx); err != nil {
		s.Close()
		return nil, fmt.Errorf("build the fixture: %w", err)
	}
	return s, nil
}

func (s *server) Close() {
	_ = s.db.Close()
	s.srv.Terminate()
}

// Restart starts another server as s was started, with a log directory of
// its own.
func (s *server) Restart(ctx context.Context) (ddlcorpus.Server, error) {
	o := s.opts
	if o.LogDir != "" {
		o.LogDir += "+"
		_ = os.RemoveAll(o.LogDir)
	}
	s.Close()
	return startServer(ctx, s.srv.Pin, o, s.fixture, s.release)
}

// Read reads the server's schema on a session of its own, set up by
// readoutSession: what a session caches must not carry one case's objects
// into another's readout (5.7 keeps a stored routine it parsed for
// INFORMATION_SCHEMA.PARAMETERS past the DROP DATABASE that dropped it).
func (s *server) Read(ctx context.Context) (*ddlcorpus.Snapshot, error) {
	return s.readout(ctx, false)
}

// Facts reads the relations that hold each table's id, which building the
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
	if _, err := conn.ExecContext(ctx, readoutSession(s.release)); err != nil {
		return nil, err
	}
	return readout(ctx, conn, s.release, factsOnly)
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

// readOnlySchemas are the releases with read-only databases.
var readOnlySchemas = mustRange("8.0.22+")

// Reset drops every database a user made and builds the fixture again, in a
// session with the server's settings.
func (s *server) Reset(ctx context.Context) error {
	// A read-only database (8.0.22+) refuses to be dropped until it is
	// writable again.
	query := "SELECT SCHEMA_NAME, '' FROM information_schema.SCHEMATA WHERE SCHEMA_NAME " + userSchema
	if readOnlySchemas.Has(s.release) {
		query = "SELECT s.SCHEMA_NAME, IFNULL(e.OPTIONS, '') FROM information_schema.SCHEMATA s " +
			"LEFT JOIN information_schema.SCHEMATA_EXTENSIONS e USING (SCHEMA_NAME) WHERE s.SCHEMA_NAME " + userSchema
	}
	conn, end, err := s.session(ctx)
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
		var name, opts string
		if err := rows.Scan(&name, &opts); err != nil {
			rows.Close()
			return err
		}
		dbs = append(dbs, name)
		if strings.Contains(opts, "READ ONLY=1") {
			readOnly = append(readOnly, name)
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
	_, err = conn.ExecContext(ctx, s.fixture)
	return err
}

// Begin opens the case's session.
func (s *server) Begin(ctx context.Context, _ ddlcorpus.Generated) (err error) {
	s.conn, s.end, err = s.session(ctx)
	return err
}

func (s *server) Setup(ctx context.Context, stmt string) error {
	_, err := s.conn.ExecContext(ctx, stmt)
	return err
}

func (s *server) Execute(ctx context.Context, stmt string, a *ddlcorpus.Answer) error {
	return execute(ctx, s.conn, s.release, stmt, a)
}

// End ends the case's session before the readout, so that nothing it holds
// (a lock, a transaction) stands in the readout's way; what it leaves behind
// it is what the statement did.
func (s *server) End() { s.end() }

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

// Forms prepares a case's statement on the debug build, which parses it
// and runs nothing, and returns the grammar rules the parse reduced. Of a
// case's setup it runs what chooses how the statement is read, the SET and
// USE statements (sql_mode, the character set, the default database), and
// nothing that changes the fixture: a parse reads no object.
func (s *server) Forms(ctx context.Context, g ddlcorpus.Generated) ([]string, error) {
	conn, end, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	defer end()
	// A setup is one string of statements; only those that set how the
	// session reads statements run here.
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
	logPath := filepath.Join(s.srv.LogDir, "error.log")
	if _, err := conn.ExecContext(ctx, "SET SESSION debug = 'd,parser_debug'"); err != nil {
		return nil, err
	}
	from, err := fileSize(logPath)
	if err != nil {
		return nil, err
	}
	_, perr := conn.ExecContext(ctx, "PREPARE omni_form FROM "+sqlString(g.Statement))
	to, err := fileSize(logPath)
	if err != nil {
		return nil, err
	}
	if _, err := conn.ExecContext(ctx, "SET SESSION debug = ''"); err != nil {
		return nil, err
	}
	if perr == nil {
		if _, err := conn.ExecContext(ctx, "DEALLOCATE PREPARE omni_form"); err != nil {
			return nil, err
		}
	}
	log, err := readRange(logPath, from, to)
	if err != nil {
		return nil, err
	}
	// The log holds PREPARE's own parse, then the statement's, then those of
	// the views, triggers and routines that opening its tables reads.
	parses := strings.Split(log, "Starting parse\n")
	if len(parses) < 3 {
		return nil, fmt.Errorf("the debug build logged %d parses preparing %q, want at least 2", len(parses)-1, g.Statement)
	}
	return dedupe(reductions(parses[2])), nil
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

// Site runs a refused case again on the debug build, tracing it, and names
// the site of the error the trace shows raised.
func (s *server) Site(ctx context.Context, g ddlcorpus.Generated) (*ddlcorpus.Answer, []string, error) {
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
	tracePath := filepath.Join(s.srv.LogDir, "case.trace")
	_ = os.Remove(tracePath)
	if _, err := conn.ExecContext(ctx, "SET SESSION debug = '"+debugSetting("/trace/case.trace")+"'"); err != nil {
		return nil, nil, err
	}
	a := &ddlcorpus.Answer{}
	if err := execute(ctx, conn, s.release, g.Statement, a); err != nil {
		return nil, nil, err
	}
	if _, err := conn.ExecContext(ctx, "SET SESSION debug = ''"); err != nil {
		return nil, nil, err
	}
	b, err := os.ReadFile(tracePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read the trace: %w", err)
	}
	code, _ := strconv.Atoi(a.Code)
	var stack []string
	a.Site, a.File, stack, _ = siteOf(readTrace(string(b)), code)
	return a, stack, nil
}

// crashSite opens the site of a refusal the debug build died on: the
// release build refuses where the debug build asserts.
const crashSite = "the debug build "

var (
	assertion = regexp.MustCompile("(?:^|/)((?:sql|storage|include|mysys|strings)/[^:]+:[0-9]+): .*Assertion `(.*)' failed")
	signal    = regexp.MustCompile("mysqld got (signal [0-9]+)")
)

// Crashed reads why the server died, nil if it is up and its log says
// nothing of a crash. A dying server can still answer a ping while it
// writes its stack, and its log can lag its death, so it looks for a
// second.
func (s *server) Crashed() *ddlcorpus.Death {
	deadline := time.Now().Add(5 * time.Second)
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		if b, err := os.ReadFile(filepath.Join(s.srv.LogDir, "error.log")); err == nil {
			log := string(b)
			if m := assertion.FindAllStringSubmatch(log, -1); len(m) > 0 {
				last := m[len(m)-1]
				what := "asserts " + last[2]
				return &ddlcorpus.Death{What: what, Site: crashSite + what, File: last[1]}
			}
			if m := signal.FindAllStringSubmatch(log, -1); len(m) > 0 {
				what := "got " + m[len(m)-1][1]
				return &ddlcorpus.Death{What: what, Site: crashSite + what, File: "?"}
			}
		}
		up := s.db.PingContext(context.Background()) == nil
		if up && time.Since(start) > time.Second || time.Now().After(deadline) {
			return nil
		}
	}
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
